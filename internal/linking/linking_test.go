package linking_test

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"app/internal/linking"
)

const returnURL = "https://app.example/tools/apps/github/callback"

func service(t *testing.T, github http.HandlerFunc) *linking.Service {
	t.Helper()
	svc, err := linking.New(linking.Config{GitHub: linking.GitHub{ClientID: "client", ClientSecret: "client-secret", Slug: "our-app"}})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewTLSServer(github)
	t.Cleanup(server.Close)
	svc.UseServer(server.Listener.Addr().String(), server.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs)
	return svc
}

func answer(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

func TestSignInAtGitHub(t *testing.T) {
	svc := service(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Host + r.URL.Path {
		case "github.com/login/oauth/access_token":
			for name, want := range map[string]string{
				"client_id": "client", "client_secret": "client-secret", "code": "the-code", "code_verifier": "the-verifier", "redirect_uri": returnURL,
			} {
				if got := r.PostFormValue(name); got != want {
					t.Errorf("%s = %q, want %q", name, got, want)
				}
			}
			if r.Header.Get("Accept") != "application/json" || r.URL.RawQuery != "" {
				t.Errorf("asked for %q with query %q", r.Header.Get("Accept"), r.URL.RawQuery)
			}
			_, _ = io.WriteString(w, `{"access_token":"ghu_1","expires_in":28800,"refresh_token":"ghr_1","token_type":"bearer","scope":""}`)
		case "api.github.com/user":
			if r.Header.Get("Authorization") != "Bearer ghu_1" || r.Header.Get("User-Agent") == "" {
				t.Error("asked for the user without the new token or a user agent")
			}
			_, _ = io.WriteString(w, `{"login":"octocat"}`)
		default:
			t.Errorf("unexpected request to %s%s", r.Host, r.URL.Path)
		}
	})

	address, err := svc.SignInURL("github", returnURL, "the-state", "the-verifier")
	if err != nil {
		t.Fatal(err)
	}
	page, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("the-verifier"))
	query := page.Query()
	if page.Host != "github.com" || query.Get("state") != "the-state" || query.Get("redirect_uri") != returnURL ||
		query.Get("code_challenge") != base64.RawURLEncoding.EncodeToString(sum[:]) || query.Get("code_challenge_method") != "S256" ||
		strings.Contains(address, "the-verifier") || strings.Contains(address, "secret") {
		t.Errorf("sign-in address %s", address)
	}

	tokens, label, err := svc.Exchange(t.Context(), "github", "the-code", "the-verifier", returnURL)
	if err != nil || label != "octocat" || string(tokens.Access) != "ghu_1" || string(tokens.Refresh) != "ghr_1" || tokens.ExpiresIn != 8*time.Hour {
		t.Errorf("exchange: label %q, expires in %s, %v", label, tokens.ExpiresIn, err)
	}
	if text := fmt.Sprintf("%v %+v %#v", tokens, tokens, tokens); strings.Contains(text, "gh") {
		t.Errorf("tokens print as %s", text)
	}
}

// Only an answer about this person's sign-in may disconnect them.
func TestRefreshErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		handler http.HandlerFunc
		refused bool
	}{
		"dead refresh token":  {answer(http.StatusOK, `{"error":"bad_refresh_token","error_description":"The refresh token passed is incorrect or expired."}`), true},
		"our secret is wrong": {answer(http.StatusOK, `{"error":"incorrect_client_credentials"}`), false},
		"GitHub is down":      {answer(http.StatusBadGateway, `<html>`), false},
		"rate limited":        {answer(http.StatusTooManyRequests, `{"message":"slow down"}`), false},
		"no token":            {answer(http.StatusOK, `{}`), false},
		"an error with token": {answer(http.StatusInternalServerError, `{"access_token":"ghu_secret"}`), false},
		"a redirect": {func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/elsewhere" {
				t.Error("followed a redirect with our secret")
			}
			http.Redirect(w, r, "https://github.com/elsewhere", http.StatusTemporaryRedirect)
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			tokens, err := service(t, tc.handler).Refresh(t.Context(), "github", []byte("ghr_secret"))
			if err == nil || errors.Is(err, linking.ErrRefused) != tc.refused || len(tokens.Access) != 0 {
				t.Fatalf("error = %v, want refused = %t", err, tc.refused)
			}
			if strings.Contains(err.Error(), "secret") {
				t.Errorf("the error shows a secret: %v", err)
			}
		})
	}
}

func TestCancelEndsOneTokenOnly(t *testing.T) {
	for status, ok := range map[int]bool{
		http.StatusNoContent: true, http.StatusNotFound: true, http.StatusUnprocessableEntity: true, http.StatusInternalServerError: false,
	} {
		svc := service(t, func(w http.ResponseWriter, r *http.Request) {
			id, secret, _ := r.BasicAuth()
			body, _ := io.ReadAll(r.Body)
			if r.Method != http.MethodDelete || r.Host+r.URL.Path != "api.github.com/applications/client/token" ||
				id != "client" || secret != "client-secret" || string(body) != `{"access_token":"ghu_1"}` {
				t.Errorf("%s %s%s", r.Method, r.Host, r.URL.Path)
			}
			w.WriteHeader(status)
		})
		if err := svc.Cancel(t.Context(), "github", []byte("ghu_1")); (err == nil) != ok {
			t.Errorf("status %d: %v", status, err)
		}
	}
}

func TestAnAppWithoutSignInDetails(t *testing.T) {
	svc, err := linking.New(linking.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if svc.Configured("github") || svc.ManageURL("github") != "" {
		t.Error("GitHub is offered without its details")
	}
	if _, err := svc.Refresh(context.Background(), "github", nil); !errors.Is(err, linking.ErrNotConfigured) {
		t.Errorf("refresh = %v, want ErrNotConfigured", err)
	}
	if _, err := linking.New(linking.Config{GitHub: linking.GitHub{ClientID: "client"}}); err == nil {
		t.Error("half of the details were accepted")
	}
}
