// Package tools lists, describes and calls the tools that agents can use.
package tools

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
	"unicode/utf8"

	"go.laravel.com/web"

	"app/handlers/api"
	"app/internal/relay"
	"app/services"
)

// RawInput leaves input validation to the catalog by setting web.Route.Standard,
// the flag the router sets for Router.Handle routes. ParseInput runs after route
// middleware, just before the handler, and leaves the body unread with this flag.
// TestToolCallPassesThroughProviderResponses checks that argument whitespace survives.
func RawInput(r *web.Request, next web.Next) *web.Response {
	route := r.Route()
	route.Standard = true
	r.SetRoute(route)

	// Laravel checks the query field count before reading the body.
	request := r.Request.WithContext(r.Context())
	url := *request.URL
	url.RawQuery = ""
	request.URL = &url
	return next(r.WithHTTP(request))
}

// Call forwards one tool call on the authenticated workspace's key.
func Call(r *web.Request) *web.Response {
	orgID, keyID := api.Current(r)
	args, err := io.ReadAll(r.Body)
	if err != nil {
		return web.Fail(err)
	}
	if len(args) == 0 {
		args = []byte("{}")
	}

	result, err := services.From(r).Relay.Forward(r, relay.ForwardRequest{
		OrgID: orgID, APIKeyID: keyID, ProviderID: r.PathValue("provider"), ToolID: r.PathValue("tool"), Args: args,
	})
	if err != nil {
		response := callError(r, err)
		var recorded *relay.CallError
		if errors.As(err, &recorded) {
			response.WithHeader("X-AR-Call-ID", strconv.FormatInt(recorded.CallID, 10))
		}
		return response
	}

	result.Header.Set("X-AR-Call-ID", strconv.FormatInt(result.CallID, 10))
	result.Header.Set("Content-Security-Policy", "sandbox")
	result.Header.Set("X-Content-Type-Options", "nosniff")
	// A buffered Response sends bytes directly and keeps the provider's media type.
	// A nil Content-Type entry suppresses net/http sniffing when the provider omitted it.
	if _, ok := result.Header["Content-Type"]; !ok {
		result.Header["Content-Type"] = nil
	}
	return &web.Response{Status: result.Status, Header: result.Header, Body: result.Body}
}

func callError(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, relay.ErrToolNotFound):
		return toolNotFound()
	case errors.Is(err, relay.ErrInvalidArgs):
		message := "Invalid arguments."
		var invalid *relay.InvalidArgsError
		if errors.As(err, &invalid) {
			message = truncateDetail(invalid.Detail)
		}
		return api.ErrorResponse(http.StatusUnprocessableEntity, "invalid_arguments", message)
	case errors.Is(err, relay.ErrUnpriced):
		return api.ErrorResponse(http.StatusServiceUnavailable, "tool_unavailable", "This tool can't be called right now.")
	case errors.Is(err, relay.ErrBusy):
		return api.ErrorResponse(http.StatusServiceUnavailable, "busy", "Too many calls right now. Retry shortly.").
			WithHeader("Retry-After", "1")
	case errors.Is(err, relay.ErrTooManyCalls):
		return api.ErrorResponse(http.StatusTooManyRequests, "too_many_calls",
			"This workspace has too many calls running. Retry when one of them finishes.").
			WithHeader("Retry-After", "1")
	case errors.Is(err, relay.ErrCredentialRequired):
		return api.ErrorResponse(http.StatusForbidden, "credential_required", "Someone in the workspace must connect this provider first: "+
			connectURL(r, r.PathValue("provider"), r.PathValue("tool")))
	case errors.Is(err, relay.ErrBudgetExceeded):
		return api.ErrorResponse(http.StatusPaymentRequired, "budget_exceeded", budgetMessage(err))
	case errors.Is(err, relay.ErrProviderTimeout):
		return api.ErrorResponse(http.StatusGatewayTimeout, "provider_timeout", "The provider didn't answer in time.")
	case errors.Is(err, relay.ErrProviderUnreachable):
		return api.ErrorResponse(http.StatusBadGateway, "provider_unreachable", "The provider couldn't be reached.")
	case errors.Is(err, relay.ErrResponseTooLarge):
		return api.ErrorResponse(http.StatusBadGateway, "provider_response_too_large", "The provider's answer was too large.")
	case errors.Is(err, relay.ErrResponseUndecodable):
		return api.ErrorResponse(http.StatusBadGateway, "provider_response_unreadable", "The provider's answer was in an encoding we can't read.")
	case errors.Is(err, relay.ErrCanceled):
		const statusClientClosedRequest = 499
		return api.ErrorResponse(statusClientClosedRequest, "canceled", "The request was canceled.")
	default:
		return web.Fail(err)
	}
}

func toolNotFound() *web.Response {
	return api.ErrorResponse(http.StatusNotFound, "tool_not_found", "No such tool.")
}

// budgetMessage names the budget, because an agent can't fix it but must tell someone who can.
func budgetMessage(err error) string {
	var exceeded *relay.BudgetExceededError
	if !errors.As(err, &exceeded) {
		return "This call doesn't fit in the monthly budget."
	}
	owner := "the workspace's"
	if exceeded.APIKeyID != 0 {
		owner = "this API key's"
	}
	return fmt.Sprintf("This call doesn't fit in %s monthly budget of %s %s. It resets at %s.",
		owner, exceeded.Limit.Decimal(), exceeded.Currency, exceeded.ResetsAt.UTC().Format(time.RFC3339))
}

func truncateDetail(message string) string {
	const maxDetail = 300
	if len(message) <= maxDetail {
		return message
	}
	end := maxDetail
	for !utf8.RuneStart(message[end]) {
		end--
	}
	return message[:end]
}
