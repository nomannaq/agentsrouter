package linking

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// GitHub is our GitHub App. Slug is its name in https://github.com/apps/<slug>.
//
// People sign in as themselves, and see private repositories only where the app
// is installed too:
// https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-a-user-access-token-for-a-github-app
type GitHub struct{ ClientID, ClientSecret, Slug string }

type github struct {
	GitHub
	http *http.Client
}

func (g github) signInURL(returnURL, state, challenge string) string {
	return "https://github.com/login/oauth/authorize?" + url.Values{
		"client_id":             {g.ClientID},
		"redirect_uri":          {returnURL},
		"state":                 {state},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
		// Without it, an app set up with tokens that never expire would give us one.
		"scope": {"offline_access"},
	}.Encode()
}

func (g github) manageURL() string {
	return "https://github.com/apps/" + url.PathEscape(g.Slug) + "/installations/new"
}

func (g github) exchange(ctx context.Context, code, verifier, returnURL string) (Tokens, error) {
	return g.token(ctx, url.Values{"code": {code}, "code_verifier": {verifier}, "redirect_uri": {returnURL}})
}

// refresh ends both old tokens: GitHub accepts each refresh token once.
func (g github) refresh(ctx context.Context, refresh []byte) (Tokens, error) {
	return g.token(ctx, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {string(refresh)}})
}

func (g github) token(ctx context.Context, form url.Values) (Tokens, error) {
	form.Set("client_id", g.ClientID)
	form.Set("client_secret", g.ClientSecret)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://github.com/login/oauth/access_token", strings.NewReader(form.Encode()))
	if err != nil {
		return Tokens{}, errors.New("invalid token request")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "agentsrouter")

	var answer struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int64  `json:"expires_in"`
		Error        string `json:"error"`
	}
	status, err := send(g.http, req, &answer)
	if err != nil {
		return Tokens{}, err
	}
	// GitHub answers 200 for errors too. Only these two are about this person.
	// The others, such as a wrong client secret, are our mistake, and must not
	// disconnect everyone.
	switch answer.Error {
	case "":
	case "bad_verification_code", "bad_refresh_token":
		return Tokens{}, ErrRefused
	default:
		return Tokens{}, fmt.Errorf("status %d with error %q", status, answer.Error)
	}
	if status != http.StatusOK || answer.AccessToken == "" {
		return Tokens{}, fmt.Errorf("status %d without a token", status)
	}
	return Tokens{
		Access: []byte(answer.AccessToken), Refresh: []byte(answer.RefreshToken),
		ExpiresIn: time.Duration(answer.ExpiresIn) * time.Second,
	}, nil
}

// cancel deletes one token. Deleting the whole grant instead would also
// disconnect the same person in their other workspaces.
func (g github) cancel(ctx context.Context, access []byte) error {
	body, err := json.Marshal(map[string]string{"access_token": string(access)})
	if err != nil {
		return err
	}
	address := "https://api.github.com/applications/" + url.PathEscape(g.ClientID) + "/token"
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, address, bytes.NewReader(body))
	if err != nil {
		return errors.New("invalid cancel request")
	}
	req.SetBasicAuth(g.ClientID, g.ClientSecret)
	setAPIHeaders(req)
	status, err := send(g.http, req, nil)
	if err != nil {
		return err
	}
	switch status {
	case http.StatusNoContent, http.StatusNotFound, http.StatusUnprocessableEntity:
		return nil // Cancelled now, or it had ended already.
	default:
		return fmt.Errorf("status %d", status)
	}
}

func (g github) label(ctx context.Context, access []byte) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/user", nil)
	if err != nil {
		return "", errors.New("invalid user request")
	}
	req.Header.Set("Authorization", "Bearer "+string(access))
	setAPIHeaders(req)
	var user struct {
		Login string `json:"login"`
	}
	status, err := send(g.http, req, &user)
	if err != nil {
		return "", err
	}
	if status != http.StatusOK || user.Login == "" {
		return "", fmt.Errorf("status %d without a login", status)
	}
	return user.Login, nil
}

func setAPIHeaders(req *http.Request) {
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "agentsrouter") // GitHub refuses requests without one.
	req.Header.Set("X-GitHub-Api-Version", "2026-03-10")
}
