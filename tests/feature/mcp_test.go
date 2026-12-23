package feature_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/internal/catalog"
	"app/internal/relay"
	"app/services"
	"app/tests"
)

var updateMCP = flag.Bool("update-mcp", false, "rewrite the saved copy of the MCP tools")

const newestMCP = "2026-07-28"

var mcpVersions = []string{"2024-11-05", "2025-03-26", "2025-06-18", "2025-11-25", newestMCP}

type mcpAnswer struct {
	Result json.RawMessage
	Error  *struct {
		Code    int
		Message string
		Data    json.RawMessage
	}
}

type mcpResult struct {
	Content []struct{ Type, Text string }
	IsError bool
	Meta    map[string]any `json:"_meta"`
}

func (r mcpResult) text() string {
	var parts []string
	for _, content := range r.Content {
		parts = append(parts, content.Text)
	}
	return strings.Join(parts, "\n")
}

// mcpMessage is one message as a client of that version sends it.
func mcpMessage(t *testing.T, version string, id int, method string, params map[string]any) []byte {
	t.Helper()
	sent := map[string]any{}
	for name, value := range params {
		sent[name] = value
	}
	if version == newestMCP {
		sent["_meta"] = map[string]any{
			"io.modelcontextprotocol/protocolVersion":    version,
			"io.modelcontextprotocol/clientInfo":         map[string]string{"name": "test", "version": "1"},
			"io.modelcontextprotocol/clientCapabilities": map[string]any{},
		}
	}
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": sent})
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func mcpRequest(ctx context.Context, token, version, method, name string, body []byte) *http.Request {
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/v1/mcp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+token)
	if version != "2024-11-05" { // It has no version header.
		req.Header.Set("MCP-Protocol-Version", version)
	}
	if version == newestMCP {
		req.Header.Set("Mcp-Method", method)
		if name != "" {
			req.Header.Set("Mcp-Name", name)
		}
	}
	return req
}

// mcpAnswers reads the answers from a stream or a plain JSON body.
func mcpAnswers(t *testing.T, res *webtest.Response) []mcpAnswer {
	t.Helper()
	var answers []mcpAnswer
	for line := range strings.Lines(res.Body) {
		line = strings.TrimSpace(line)
		data, ok := strings.CutPrefix(line, "data:")
		if !ok && !strings.HasPrefix(line, "{") {
			continue
		}
		var answer mcpAnswer
		if err := json.Unmarshal([]byte(data), &answer); err != nil {
			t.Fatalf("answer %q: %v", data, err)
		}
		answers = append(answers, answer)
	}
	return answers
}

func (f toolFixture) mcp(t *testing.T, version, method string, params map[string]any) mcpAnswer {
	t.Helper()
	name, _ := params["name"].(string)
	res := f.client.Do(mcpRequest(t.Context(), f.token, version, method, name, mcpMessage(t, version, 1, method, params)))
	answers := mcpAnswers(t, res)
	if len(answers) != 1 {
		t.Fatalf("%s %s: status %d with %d answers: %s", version, method, res.Status, len(answers), res.Body)
	}
	return answers[0]
}

func (f toolFixture) mcpTool(t *testing.T, version, tool string, args any) mcpResult {
	t.Helper()
	answer := f.mcp(t, version, "tools/call", map[string]any{"name": tool, "arguments": args})
	if answer.Error != nil {
		t.Fatalf("%s %s: error %+v", version, tool, answer.Error)
	}
	var result mcpResult
	if err := json.Unmarshal(answer.Result, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

type mcpFound struct {
	Tools []struct {
		Tool, Price string
		DataRegion  string `json:"data_region"`
		Connected   bool
		ConnectURL  string `json:"connect_url"`
	}
	Matches int
}

func (f toolFixture) mcpSearch(t *testing.T, args any) mcpFound {
	t.Helper()
	result := f.mcpTool(t, newestMCP, "search_tools", args)
	var found mcpFound
	if err := json.Unmarshal([]byte(result.text()), &found); err != nil || result.IsError {
		t.Fatalf("search %v: %s, error %v", args, result.text(), err)
	}
	return found
}

func (f toolFixture) assertMCPError(t *testing.T, args any, tool, want string) mcpResult {
	t.Helper()
	result := f.mcpTool(t, newestMCP, tool, args)
	if !result.IsError || result.text() != want {
		t.Errorf("%s %v = %q (error %v), want %q", tool, args, result.text(), result.IsError, want)
	}
	return result
}

func echoProvider(t *testing.T) *httptest.Server {
	t.Helper()
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != testToolSecret || r.Header.Get("Authorization") != "" {
			t.Error("provider got unexpected credentials")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.Copy(w, r.Body)
	}))
	t.Cleanup(upstream.Close)
	return upstream
}

func TestEveryMCPVersionFindsAndCallsTools(t *testing.T) {
	for _, version := range mcpVersions {
		t.Run(version, func(t *testing.T) {
			f := newToolFixture(t)
			if version != newestMCP {
				hello := f.mcp(t, version, "initialize", map[string]any{
					"protocolVersion": version, "capabilities": map[string]any{}, "clientInfo": map[string]string{"name": "test", "version": "1"},
				})
				if !strings.Contains(string(hello.Result), `"protocolVersion":"`+version+`"`) || !strings.Contains(string(hello.Result), "instructions") {
					t.Errorf("initialize = %s", hello.Result)
				}
			}
			if list := f.mcp(t, version, "tools/list", nil); !strings.Contains(string(list.Result), `"call_tool"`) {
				t.Errorf("tools/list = %s", list.Result)
			}
			if got := f.mcpTool(t, version, "search_tools", map[string]any{"query": "web search"}); !strings.Contains(got.text(), "exa/search") {
				t.Errorf("search = %s", got.text())
			}
			if got := f.mcpTool(t, version, "describe_tool", map[string]any{"tool": "exa/search"}); !strings.Contains(got.text(), `"numResults"`) {
				t.Errorf("describe = %s", got.text())
			}

			f.useProvider(toolProvider(), echoProvider(t), toolCredentials(f.credential))
			got := f.mcpTool(t, version, "call_tool", map[string]any{"tool": "demo/search", "arguments": map[string]string{"q": " a "}})
			if got.IsError || got.text() != `{"q":" a "}` || got.Meta["agentsrouter.io/guard"] != "unscanned" {
				t.Errorf("call = %+v", got)
			}
			tests.InOrg(t, f.client.Context(), f.orgID)
			f.client.AssertDatabaseHas("calls", db.Values{
				"id": got.Meta["agentsrouter.io/call_id"], "org_id": f.orgID, "api_key_id": f.apiKeyID, "credential_source": "own",
			})
			f.client.AssertNothingReported()
		})
	}
}

func TestMCPDiscoverAndUnknownVersion(t *testing.T) {
	f := newToolFixture(t)
	if got := f.mcp(t, newestMCP, "server/discover", nil); !strings.Contains(string(got.Result), newestMCP) || got.Error != nil {
		t.Errorf("discover = %s, %+v", got.Result, got.Error)
	}

	body := bytes.ReplaceAll(mcpMessage(t, newestMCP, 1, "tools/list", nil), []byte(newestMCP), []byte("2099-01-01"))
	req := mcpRequest(t.Context(), f.token, newestMCP, "tools/list", "", body)
	req.Header.Set("MCP-Protocol-Version", "2099-01-01")
	answers := mcpAnswers(t, f.client.Do(req).AssertStatus(http.StatusBadRequest))
	if len(answers) != 1 || answers[0].Error == nil || answers[0].Error.Code != -32022 || !strings.Contains(string(answers[0].Error.Data), newestMCP) {
		t.Errorf("unknown version = %+v", answers)
	}
}

// Agents rely on these names and inputs. Only add optional inputs. A breaking
// change needs a new tool name. Run with -update-mcp to save a wanted change,
// then npm run check:fix to format it.
func TestMCPToolsMatchTheSavedCopy(t *testing.T) {
	const path = "testdata/mcp_tools.json"
	f := newToolFixture(t)
	got := f.mcp(t, newestMCP, "tools/list", nil).Result
	if *updateMCP {
		if err := os.WriteFile(path, got, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var want bytes.Buffer
	if err := json.Compact(&want, saved); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want.Bytes()) {
		t.Errorf("the MCP tools changed:\n%s", got)
	}
}

func TestMCPSearch(t *testing.T) {
	f := newToolFixture(t) // It has a key for Exa only.
	all := len(services.From(f.client.Context()).Catalog.Search(catalog.Filter{}))
	if found := f.mcpSearch(t, nil); len(found.Tools) != 10 || found.Matches != all {
		t.Errorf("no filter: %d tools of %d, want 10 of %d", len(found.Tools), found.Matches, all)
	}
	if found := f.mcpSearch(t, map[string]any{"limit": 50}); len(found.Tools) != min(all, 50) {
		t.Errorf("limit 50: %d tools", len(found.Tools))
	}
	found := f.mcpSearch(t, map[string]any{"connected": true, "limit": 50})
	if len(found.Tools) == 0 {
		t.Error("no connected tools")
	}
	for _, tool := range found.Tools {
		if !strings.HasPrefix(tool.Tool, "exa/") || !tool.Connected || tool.ConnectURL != "" {
			t.Errorf("connected search returned %+v", tool)
		}
	}
	// Models often send every field, also the ones they don't need.
	found = f.mcpSearch(t, map[string]any{"data_region": "eu", "category": "", "provider": "", "query": ""})
	if len(found.Tools) == 0 {
		t.Error("no EU tools")
	}
	for _, tool := range found.Tools {
		want := fmt.Sprintf("http://localhost/tools/%s?workspace=%d", tool.Tool, f.orgID)
		if tool.DataRegion != "eu" || !strings.Contains(tool.Price, " per call") && !strings.Contains(tool.Price, "up to") || !tool.Connected && tool.ConnectURL != want {
			t.Errorf("eu search returned %+v", tool)
		}
	}
	if found := f.mcpSearch(t, map[string]any{"query": "xylophone"}); found.Tools == nil || found.Matches != 0 {
		t.Errorf("no match = %+v", found)
	}

	if found := f.mcpSearch(t, json.RawMessage(`{"limit":3.0}`)); len(found.Tools) != 3 {
		t.Errorf("limit 3.0: %d tools", len(found.Tools))
	}

	const badLimit = "invalid_query: limit must be a whole number from 1 to 50."
	f.assertMCPError(t, map[string]any{"limit": 1.5}, "search_tools", badLimit)
	for want, args := range map[string]map[string]any{
		badLimit: {"limit": 0},
		"invalid_query: Unknown data_region. Use eu, us, global or unknown.":  {"data_region": "EU"},
		"invalid_query: query must be valid UTF-8 of at most 200 characters.": {"query": strings.Repeat("a", 201)},
	} {
		f.assertMCPError(t, args, "search_tools", want)
	}
	for want, args := range map[string]any{
		`Invalid input: unknown field "catgory".`: map[string]any{"catgory": "people"},
		"limit must be a whole number.":           map[string]any{"limit": "many"},
		"connected must be true or false.":        map[string]any{"connected": "true"},
		"category must be a string.":              map[string]any{"category": []string{"people"}},
		"The input must be an object.":            []int{1},
	} {
		f.assertMCPError(t, args, "search_tools", "invalid_arguments: "+want)
	}
}

func TestMCPDescribesOnlyCallableTools(t *testing.T) {
	f := newToolFixture(t)
	for _, tool := range []string{"decodo/scrape", "exa/nothing", "exa", ""} {
		f.assertMCPError(t, map[string]any{"tool": tool}, "describe_tool", "tool_not_found: "+unknownMCPTool)
	}
}

const unknownMCPTool = "No such tool. Pass a tool's name as search_tools returns it, such as exa/search."

// A new field on a catalog type must not reach customers by accident.
func TestMCPAnswersHoldNoInternalFields(t *testing.T) {
	f := newToolFixture(t)
	allowed := documentedFields(t)
	for _, name := range []string{"matches", "example_arguments"} {
		allowed[name] = true
	}
	bodies := []string{f.mcpTool(t, newestMCP, "search_tools", map[string]any{"limit": 50}).text()}
	for _, m := range services.From(f.client.Context()).Catalog.Search(catalog.Filter{}) {
		body := f.mcpTool(t, newestMCP, "describe_tool", map[string]any{"tool": m.Provider.ID + "/" + m.Tool.ID}).text()
		if strings.Contains(body, m.Provider.BaseURL) || strings.Contains(body, m.Provider.Approval.BYOKEvidence) {
			t.Errorf("%s/%s shows the provider's address or our approval notes", m.Provider.ID, m.Tool.ID)
		}
		bodies = append(bodies, strings.Replace(body, `"example_arguments"`, `"example"`, 1))
	}
	for _, body := range bodies {
		var value any
		if err := json.Unmarshal([]byte(body), &value); err != nil {
			t.Fatal(err)
		}
		checkFields(t, value, allowed)
	}
}

func TestMCPShowsOnlyTheKeysWorkspace(t *testing.T) {
	f := newToolFixture(t)
	other, otherOrg := tests.VerifiedUser(t, f.client)
	token, _, err := services.From(f.client.Context()).Accounts.CreateKey(f.client.Context(), otherOrg, other.ID, "other", nil)
	if err != nil {
		t.Fatal(err)
	}
	f.token = token
	if found := f.mcpSearch(t, map[string]any{"connected": true}); found.Matches != 0 {
		t.Errorf("another workspace's connections are shown: %+v", found)
	}
	f.assertMCPError(t, map[string]any{"tool": "exa/answer", "arguments": map[string]string{"query": "x"}}, "call_tool",
		fmt.Sprintf("credential_required: Someone in the workspace must connect this provider first: http://localhost/tools/exa/answer?workspace=%d", otherOrg))
}

func TestMCPCallShowsWhatTheProviderAnswered(t *testing.T) {
	long := strings.Repeat("界", 50_000) // 150,000 bytes
	for _, tc := range []struct {
		name              string
		status            int
		contentType, body string
		isError           bool
		want              []string
	}{
		{"json", 200, "application/json", `{"n":12345678901234567890}`, false, []string{`{"n":12345678901234567890}`}},
		{"empty", 204, "", "", false, []string{"The provider's answer was empty."}},
		{"provider error", 422, "application/json", `{"error":"bad q"}`, true, []string{"The provider answered with HTTP 422.", `{"error":"bad q"}`}},
		{"redirect", 302, "text/plain", "", true, []string{"The provider answered with HTTP 302.", "The provider's answer was empty."}},
		{"long type", 200, "x/" + strings.Repeat("y", 500), "\xff", false, []string{
			`The provider answered with 1 bytes that aren't text ("x/` + strings.Repeat("y", 98) + `"), which can't be shown here.`,
		}},
		{"image", 200, "image/png", "\x89PNG\xff", false, []string{`The provider answered with 5 bytes that aren't text ("image/png"), which can't be shown here.`}},
		{"broken text", 200, "text/html", "caf\xe9", false, []string{"caf\uFFFD"}},
		{"long", 200, "text/plain", long, false, []string{
			long[:139_998], "The answer was cut: this is the start of 150000 bytes. Ask for fewer or smaller results to get all of it.",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newToolFixture(t)
			upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", tc.contentType)
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer upstream.Close()
			f.useProvider(toolProvider(), upstream, toolCredentials(f.credential))
			got := f.mcpTool(t, newestMCP, "call_tool", map[string]any{"tool": "demo/search"})
			var texts []string
			for _, content := range got.Content {
				texts = append(texts, content.Text)
			}
			if got.IsError != tc.isError || !slices.Equal(texts, tc.want) {
				t.Errorf("got %.300q (error %v)", texts, got.IsError)
			}
		})
	}
}

func TestMCPCallErrors(t *testing.T) {
	f := newToolFixture(t)
	call := map[string]any{"tool": "demo/search", "arguments": map[string]any{}}
	f.useProvider(toolProvider(), echoProvider(t), toolCredentials(f.credential))
	f.assertMCPError(t, map[string]any{"tool": "nobody/search"}, "call_tool", "tool_not_found: "+unknownMCPTool)
	f.assertMCPError(t, map[string]any{"tool": "demo"}, "call_tool", "tool_not_found: "+unknownMCPTool)
	f.assertMCPError(t, map[string]any{"tool": "demo/search", "arguments": map[string]any{"nope": 1}}, "call_tool",
		"invalid_arguments: unknown parameter (allowed: q, empty)")
	f.assertMCPError(t, map[string]any{"tool": "demo/search", "arguments": `{"q":"x"}`}, "call_tool",
		"invalid_arguments: arguments must be an object, not a string or a list.")

	if got := f.mcpTool(t, newestMCP, "call_tool", map[string]any{"tool": "demo/search", "arguments": nil}); got.IsError || got.text() != "{}" {
		t.Errorf("null arguments = %+v", got)
	}

	closed := echoProvider(t)
	f.useProvider(toolProvider(), closed, toolCredentials(f.credential))
	closed.Close()
	if got := f.assertMCPError(t, call, "call_tool", "provider_unreachable: The provider couldn't be reached."); got.Meta["agentsrouter.io/call_id"] == nil {
		t.Error("a recorded call has no call ID")
	}
	f.client.AssertNothingReported()

	secret := errors.New("internal detail")
	f.useProvider(toolProvider(), echoProvider(t), toolCredentials(func(context.Context, int64, string) (relay.Credential, error) {
		return relay.Credential{}, secret
	}))
	f.assertMCPError(t, call, "call_tool", "internal_error: Something went wrong on our side. Try again later.")
	f.client.AssertReported(secret)

	f.useProvider(toolProvider(), echoProvider(t), toolCredentials(func(context.Context, int64, string) (relay.Credential, error) {
		panic("internal detail")
	}))
	answer := f.mcp(t, newestMCP, "tools/call", map[string]any{"name": "call_tool", "arguments": call})
	if answer.Error == nil || answer.Error.Message != "Something went wrong on our side. Try again later." {
		t.Errorf("a panic answered %+v", answer)
	}
	if answer := f.mcp(t, newestMCP, "tools/call", map[string]any{"name": "nothing"}); answer.Error == nil || answer.Error.Code != -32602 {
		t.Errorf("unknown MCP tool answered %+v", answer)
	}
}

// Before 2026-07-28 the spec says that a lost connection doesn't cancel a call.
func TestMCPHangingUp(t *testing.T) {
	for _, tc := range []struct {
		version, outcome string
		answersAfter     time.Duration
	}{
		{"2025-11-25", "completed", 200 * time.Millisecond},
		{newestMCP, "canceled", 5 * time.Second},
	} {
		t.Run(tc.version, func(t *testing.T) {
			f := newToolFixture(t)
			ctx, hangUp := context.WithCancel(t.Context())
			defer hangUp()
			upstream := httptest.NewTLSServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body) // The server only notices a hang-up once the body is read.
				hangUp()
				select {
				case <-r.Context().Done():
				case <-time.After(tc.answersAfter):
				}
			}))
			defer upstream.Close()
			p := toolProvider()
			p.Tools[0].Timeout = 10 * time.Second
			f.useProvider(p, upstream, toolCredentials(f.credential))
			f.client.Do(mcpRequest(ctx, f.token, tc.version, "tools/call", "call_tool",
				mcpMessage(t, tc.version, 1, "tools/call", map[string]any{"name": "call_tool", "arguments": map[string]any{"tool": "demo/search"}})))
			tests.InOrg(t, f.client.Context(), f.orgID)
			f.client.AssertDatabaseHas("calls", db.Values{"org_id": f.orgID, "outcome": tc.outcome})
		})
	}
}

// The budget is the relay's, so MCP must not be a way around it.
func TestMCPCallsCountAgainstTheBudget(t *testing.T) {
	f := newToolFixture(t)
	f.useProvider(toolProvider(), echoProvider(t), toolCredentials(f.credential))
	f.setLimit(t, f.apiKeyID, 2)
	call := map[string]any{"tool": "demo/search", "arguments": map[string]any{}}
	for range 2 {
		if got := f.mcpTool(t, newestMCP, "call_tool", call); got.IsError {
			t.Fatalf("call = %s", got.text())
		}
	}
	if got := f.mcpTool(t, newestMCP, "call_tool", call); !got.IsError || !strings.HasPrefix(got.text(), "budget_exceeded: ") || got.Meta["agentsrouter.io/call_id"] == nil {
		t.Errorf("over budget = %+v", got)
	}
}

func TestMCPNeedsAKeyAndRefusesOtherWebsites(t *testing.T) {
	f := newToolFixture(t)
	body := mcpMessage(t, newestMCP, 1, "tools/list", nil)
	request := func(token string) *http.Request {
		return mcpRequest(t.Context(), token, newestMCP, "tools/list", "", body)
	}
	f.client.Do(request("wrong")).AssertUnauthorized().AssertHeaderContains("WWW-Authenticate", "Bearer resource_metadata=")
	missing := request("")
	missing.Header.Del("Authorization")
	missing.URL.RawQuery = "key=" + f.token
	f.client.Do(missing).AssertUnauthorized()

	// Browsers say where a request comes from: new ones in both headers, old ones only in Origin.
	for _, site := range []string{"cross-site", ""} {
		foreign := request(f.token)
		foreign.Header.Set("Origin", "https://evil.example")
		foreign.Header.Set("Sec-Fetch-Site", site)
		f.client.Do(foreign).AssertForbidden()
	}

	large := mcpRequest(t.Context(), f.token, newestMCP, "tools/list", "", bytes.Repeat([]byte(" "), 1<<20+1))
	f.client.Do(large).AssertStatus(http.StatusRequestEntityTooLarge)

	get := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/mcp", nil)
	get.Header.Set("Authorization", "Bearer "+f.token)
	f.client.Do(get).AssertStatus(http.StatusMethodNotAllowed)

	listen := f.mcp(t, newestMCP, "subscriptions/listen", map[string]any{"notifications": map[string]any{"toolsListChanged": true}})
	if listen.Error == nil || listen.Error.Code != -32601 {
		t.Errorf("listen = %+v", listen)
	}
}

func TestEveryMCPMessageInABatchIsCounted(t *testing.T) {
	const version = "2025-03-26"
	f := newToolFixture(t)
	f.client.Freeze() // Otherwise the limit gives requests back meanwhile.
	messages := make([]json.RawMessage, 125)
	for i := range messages {
		messages[i] = mcpMessage(t, version, i+1, "ping", nil)
	}
	body, err := json.Marshal(messages)
	if err != nil {
		t.Fatal(err)
	}
	res := f.client.Do(mcpRequest(t.Context(), f.token, version, "", "", body)).AssertOK()
	refused := strings.Count(res.Body, `"code":-32000`)
	if ids := strings.Count(res.Body, `"id":`); ids != 125 || refused != 5 {
		t.Errorf("%d answers with %d refused, want 125 with 5", ids, refused)
	}
	f.client.Do(mcpRequest(t.Context(), f.token, version, "", "", mcpMessage(t, version, 1, "ping", nil))).AssertTooManyRequests()
}
