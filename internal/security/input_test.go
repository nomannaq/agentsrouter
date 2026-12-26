package security

import (
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

func checkInput(t *testing.T, args string) Input {
	t.Helper()
	got := service().CheckInput(t.Context(), []byte(args))
	if !got.Finished {
		t.Errorf("not finished: %+v", got)
	}
	return got
}

func TestSecretsInInputs(t *testing.T) {
	slashes := "a/b+" + pick(letters, 36) // An AWS secret can have both.
	for name, tc := range map[string]struct{ args, rule, place string }{
		"plain":               {`{"q":"` + githubKey + `"}`, "github-pat", "/q"},
		"in a sentence":       {`{"q":"please use ` + claudeKey + `, thanks"}`, "anthropic-api-key", "/q"},
		"our own":             {`{"q":"` + ownKey + `"}`, "agentsrouter-key", "/q"},
		"in a list":           {`{"urls":["https://a.example","https://b.example/?k=` + githubKey + `"]}`, "github-pat", "/urls/1"},
		"nested":              {`{"filter":{"names":["` + githubKey + `"]}}`, "github-pat", "/filter/names/0"},
		"JSON escape":         {`{"q":"\u0067` + githubKey[1:] + `"}`, "github-pat", "/q"},
		"invisible character": {`{"q":"` + githubKey[:9] + "\u200b" + githubKey[9:] + `"}`, "github-pat", "/q"},
		"in an address":       {`{"url":"https://a.example/` + githubKey + `/x"}`, "github-pat", "/url"},
		"percent-encoded":     {`{"url":"https://a.example/?k=%67` + githubKey[1:] + `"}`, "github-pat", "/url"},
		"encoded character after it": {
			`{"url":"https://a.example/?k=` + githubKey + `%41"}`, "github-pat", "/url",
		},
		"private key in an address": {
			`{"url":"https://a.example/?k=` + url.QueryEscape(keyBlock) + `"}`, "private-key", "/url",
		},
		"private key with %20 for spaces": {
			`{"url":"https://a.example/` + url.PathEscape(keyBlock) + `"}`, "private-key", "/url",
		},
		"form-encoded sentence": {
			`{"url":"https://a.example/?q=` + url.QueryEscape("my key is "+claudeKey+" thanks") + `"}`, "anthropic-api-key", "/url",
		},
		"form-encoded private key": {
			`{"q":"` + strings.NewReplacer(" ", "+", "\n", "+").Replace(keyBlock) + `"}`, "private-key", "/q",
		},
		"a + in the key": {
			`{"q":"caf%C3%A9 AWS_ACCESS_KEY_ID=` + awsID + ` AWS_SECRET_ACCESS_KEY=` + slashes + `"}`, "aws-access-token", "/q",
		},
		"encoded invisible character": {
			`{"url":"https://a.example/?k=` + url.QueryEscape(githubKey[:9]+"\u200b"+githubKey[9:]) + `"}`, "github-pat", "/url",
		},
		"token called a cursor in an address": {`{"url":"https://a.example/?cursor=` + signed + `"}`, "jwt", "/url"},
		"token called a cursor in a text":     {`{"q":"nextCursor: ` + signed + `"}`, "jwt", "/q"},
		"token called a cursor in a list":     {`{"q":["cursor=","` + signed + `"]}`, "jwt", "/q/1"},
		"token in another parameter":          {`{"q":"` + signed + `"}`, "jwt", "/q"},
		"known key in a curl command": {
			`{"q":"curl -H 'Authorization: Bearer ` + githubKey + `' https://a.example"}`, "github-pat", "/q",
		},
		"AWS key in an address": {
			`{"url":"https://a.example/?` + url.Values{"aws_access_key_id": {awsID}, "aws_secret_access_key": {slashes}}.Encode() + `"}`, "aws-access-token", "/url",
		},
	} {
		t.Run(name, func(t *testing.T) {
			got := checkInput(t, tc.args)
			if !got.Secret || len(got.Findings) == 0 {
				t.Fatalf("got %+v, want a secret", got)
			}
			if first := got.Findings[0]; first.Rule != tc.rule || first.Place != tc.place || first.Confidence != ConfidenceHigh {
				t.Errorf("first finding: got %+v, want %s at %s", first, tc.rule, tc.place)
			}
		})
	}
}

func TestHarmlessInputs(t *testing.T) {
	for name, args := range map[string]string{
		"nothing":        `{}`,
		"words":          `{"q":"how do API keys such as ghp_ and sk-ant- work?","n":10}`,
		"percent signs":  `{"q":"100%25 of 50%ab, caf%C3%A9 %22quoted%22 \\%41"}`,
		"page cursor":    `{"cursor":"` + signed + `"}`,
		"page token":     `{"next_token":"` + signed + `","q":"a+b%20c"}`,
		"AWS key ID":     `{"url":"https://a.example/f?X-Amz-Credential=` + awsID + `%2F20261226%2Feu-west-1%2Fs3%2Faws4_request"}`,
		"a long input":   `{"q":"` + strings.Repeat("word ", 300_000) + `"}`, // more than a result may have
		"several inputs": `{"urls":["https://a.example/a","https://a.example/b"],"mode":"fast"}`,
	} {
		t.Run(name, func(t *testing.T) {
			if got := checkInput(t, args); got.Secret || len(got.Findings) != 0 {
				t.Errorf("got %+v, want nothing", got)
			}
		})
	}
}

func TestInputFindingsHaveTheSureOneFirst(t *testing.T) {
	for _, guess := range []string{`curl -H 'Authorization: Bearer YOUR_API_KEY_123' https://a.example`, `curl -u 'demo:YOUR_PASSWORD_123' https://a.example`, "heroku addon: 01234567-89ab-cdef-0123-456789abcdef"} {
		if got := checkInput(t, `{"q":"`+guess+`"}`); got.Secret || len(got.Findings) != 1 || got.Findings[0].Removed || got.Findings[0].Confidence != ConfidenceMedium {
			t.Errorf("%s: got %+v, want it only reported", guess, got)
		}
	}
	doubtful := `"postgres://admin:` + pick(letters, 16) + `@db.acme-prod.net:5432/app"`
	got := checkInput(t, `{"a":`+doubtful+`}`)
	if got.Secret || len(got.Findings) != 1 || got.Findings[0].Confidence != ConfidenceMedium {
		t.Errorf("a doubtful one: got %+v, want it only reported", got)
	}

	// More doubtful ones than we report, and the sure one last. The %20 makes it look twice.
	many := strings.Repeat(doubtful+",", maxFindings+5)
	for _, sure := range []string{ownKey, "%20" + ownKey, "%61" + ownKey[1:]} {
		got = checkInput(t, `{"a":[`+many+`"`+sure+`"]}`)
		if !got.Secret || len(got.Findings) != maxInputFindings || got.Findings[0].Rule != "agentsrouter-key" {
			t.Errorf("got secret %v and %d findings, first %+v", got.Secret, len(got.Findings), got.Findings[0])
		}
	}
}

func TestInputsThatCannotBeChecked(t *testing.T) {
	slow := *service()
	slow.maxTime = time.Nanosecond
	if got := slow.CheckInput(t.Context(), []byte(`{"q":"a"}`)); got.Finished {
		t.Error("out of time: got finished")
	}
	if got := service().CheckInput(t.Context(), []byte(`{"q":"`+strings.Repeat("a ", maxInput/2+1)+`"}`)); got.Finished {
		t.Error("too long: got finished")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got := service().CheckInput(ctx, []byte(`{"q":"a"}`)); got.Finished {
		t.Error("canceled: got finished")
	}
	if got := service().CheckInput(t.Context(), []byte(`{"q":`)); got.Finished {
		t.Error("broken JSON: got finished")
	}
}

func TestBothReadingsCount(t *testing.T) {
	sure, guess := Finding{Rule: "sure", Removed: true}, Finding{Rule: "guess"}
	got := Input{Finished: true, Findings: []Finding{guess}}.and(Input{Secret: true, Findings: []Finding{guess, sure}})
	if !got.Secret || got.Finished || !slices.Equal(got.Findings, []Finding{sure, guess}) {
		t.Errorf("got %+v, want an unfinished secret with the sure one first and no repeats", got)
	}
	got = Input{Secret: true, Findings: []Finding{sure}}.and(Input{Finished: true})
	if !got.Secret || got.Finished {
		t.Errorf("the other way round: got %+v", got)
	}
}

// Decoding must never break the JSON, or the call would be refused as unchecked.
func FuzzCheckInput(f *testing.F) {
	for _, seed := range []string{"", `%22`, `\%22`, `\\%5C`, `%`, `%2`, `%00`, `1+1`, "%C3%A9", `"%7D`} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		args, err := json.Marshal(map[string]string{"q": text})
		if err != nil {
			t.Skip()
		}
		if decoded := decodeQuery(args); !json.Valid(decoded) {
			t.Errorf("%s became %s", args, decoded)
		}
	})
}
