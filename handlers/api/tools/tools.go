// Package tools lists, describes and calls the tools that agents can use.
package tools

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
	"unicode/utf8"

	"go.laravel.com/config"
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
	problem, ok := CallProblem(r, err, r.PathValue("provider"), r.PathValue("tool"))
	if !ok {
		return web.Fail(err)
	}
	response := api.ErrorResponse(problem.Status, problem.Code, problem.Message)
	if problem.RetryAfter != "" {
		response.WithHeader("Retry-After", problem.RetryAfter)
	}
	return response
}

// Problem is a failed call in words an agent can act on. RetryAfter is in
// seconds, and empty when waiting doesn't help.
type Problem struct {
	Status                    int
	Code, Message, RetryAfter string
}

// CallProblem explains an error from relay.Forward. It is false for an error
// that agents must not see.
func CallProblem(ctx context.Context, err error, provider, tool string) (Problem, bool) {
	switch {
	case errors.Is(err, relay.ErrToolNotFound):
		return Problem{Status: http.StatusNotFound, Code: "tool_not_found", Message: noSuchTool}, true
	case errors.Is(err, relay.ErrInvalidArgs):
		message := "Invalid arguments."
		var invalid *relay.InvalidArgsError
		if errors.As(err, &invalid) {
			message = Truncate(invalid.Detail, 300)
		}
		return Problem{Status: http.StatusUnprocessableEntity, Code: "invalid_arguments", Message: message}, true
	case errors.Is(err, relay.ErrUnpriced):
		return Problem{Status: http.StatusServiceUnavailable, Code: "tool_unavailable", Message: "This tool can't be called right now."}, true
	case errors.Is(err, relay.ErrBusy):
		return Problem{http.StatusServiceUnavailable, "busy", "Too many calls right now. Retry shortly.", "1"}, true
	case errors.Is(err, relay.ErrTooManyCalls):
		return Problem{http.StatusTooManyRequests, "too_many_calls",
			"This workspace has too many calls running. Retry when one of them finishes.", "1"}, true
	case errors.Is(err, relay.ErrCredentialRequired):
		return Problem{Status: http.StatusForbidden, Code: "credential_required",
			Message: connectMessage(ctx, provider) + connectURL(ctx, provider, tool)}, true
	case errors.Is(err, relay.ErrToolNotAllowed):
		return Problem{Status: http.StatusForbidden, Code: "tool_not_allowed", Message: notAllowedMessage(ctx, err)}, true
	case errors.Is(err, relay.ErrSiteNotAllowed):
		return Problem{Status: http.StatusForbidden, Code: "site_not_allowed", Message: siteMessage(ctx, err)}, true
	case errors.Is(err, relay.ErrSecretInInput):
		return Problem{Status: http.StatusUnprocessableEntity, Code: "secret_in_input", Message: secretMessage(ctx, err)}, true
	case errors.Is(err, relay.ErrBudgetExceeded):
		return Problem{Status: http.StatusPaymentRequired, Code: "budget_exceeded", Message: budgetMessage(err)}, true
	case errors.Is(err, relay.ErrProviderTimeout):
		return Problem{Status: http.StatusGatewayTimeout, Code: "provider_timeout", Message: "The provider didn't answer in time."}, true
	case errors.Is(err, relay.ErrProviderUnreachable):
		return Problem{Status: http.StatusBadGateway, Code: "provider_unreachable", Message: "The provider couldn't be reached."}, true
	case errors.Is(err, relay.ErrResponseTooLarge):
		return Problem{Status: http.StatusBadGateway, Code: "provider_response_too_large", Message: "The provider's answer was too large."}, true
	case errors.Is(err, relay.ErrResponseUndecodable):
		return Problem{Status: http.StatusBadGateway, Code: "provider_response_unreadable",
			Message: "The provider's answer was in an encoding we can't read."}, true
	case errors.Is(err, relay.ErrCanceled):
		const statusClientClosedRequest = 499
		return Problem{Status: statusClientClosedRequest, Code: "canceled", Message: "The request was canceled."}, true
	default:
		return Problem{}, false
	}
}

// connectMessage says who can fix a missing key or account.
func connectMessage(ctx context.Context, providerID string) string {
	provider, _ := services.From(ctx).Catalog.Provider(providerID)
	if !provider.UsesAccount() {
		return "Someone in the workspace must connect this provider first: "
	}

	return "The person who created this API key or connected this agent must sign in to " + provider.Name + " and let it use their account: "
}

const noSuchTool = "No such tool."

// notAllowedMessage says who can change a key's rules, and on which page.
func notAllowedMessage(ctx context.Context, err error) string {
	key, page := "API key", "/keys"
	var refused *relay.ToolNotAllowedError
	if errors.As(err, &refused) && refused.App {
		key, page = "agent", "/keys/agents"
	}
	dashboard := config.From(ctx).App.URL
	if refused != nil && refused.SendsOut {
		return fmt.Sprintf("This tool could carry data out, and this %s can read someone's private account. "+
			"Only the person who connected that account can allow both: %s/tools/apps", key, dashboard)
	}

	return fmt.Sprintf("This %s may not use this kind of tool. An owner or admin of the workspace can change that: %s%s", key, dashboard, page)
}

// siteMessage says which site a key may not reach, and who can change its list.
func siteMessage(ctx context.Context, err error) string {
	key, page := "API key", "/keys"
	var refused *relay.SiteNotAllowedError
	if errors.As(err, &refused) && refused.App {
		key, page = "agent", "/keys/agents"
	}
	why := "and this call names none of them"
	switch {
	case refused == nil:
	case refused.Site != "":
		why = "and " + refused.Site + " isn't one of them"
	case refused.Input != "":
		why = "and we can't tell which one the input " + refused.Input + " names. Give a plain address, " +
			"such as https://example.com/page, name@example.com or example.com, as the input asks for, " +
			"with other alphabets as xn--"
	}

	return fmt.Sprintf("This %s may use this tool only with certain sites, %s. "+
		"The tool's details list them, and an owner or admin of the workspace can change them: %s%s", key, why, config.From(ctx).App.URL, page)
}

// secretMessage says which input holds a secret and of what kind, never the secret.
func secretMessage(ctx context.Context, err error) string {
	where, kind := "The input", "a secret"
	var refused *relay.SecretInInputError
	if errors.As(err, &refused) && refused.Rule != "" {
		kind = "a secret (" + refused.Rule + ")"
		if refused.Place != "" {
			where += " at " + refused.Place
		}
	}

	return fmt.Sprintf("%s holds %s, so the call wasn't sent. Leave it out. "+
		"If it isn't a secret, an owner or admin of the workspace can turn this check off: %s/settings", where, kind, config.From(ctx).App.URL)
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

// Truncate cuts text to at most limit bytes, between two characters.
func Truncate(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	for !utf8.RuneStart(text[limit]) {
		limit--
	}
	return text[:limit]
}
