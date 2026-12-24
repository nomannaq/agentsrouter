package relay_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"

	"app/internal/catalog"
	"app/internal/relay"
)

// ruledCredentials has rules, and fails the test when a call looks up a key in spite of them.
type ruledCredentials struct {
	fakeCredentials
	t     *testing.T
	allow func(ctx context.Context, orgID, apiKeyID int64, tool catalog.Tool) error
}

func (c ruledCredentials) Allow(ctx context.Context, orgID, apiKeyID int64, tool catalog.Tool) error {
	return c.allow(ctx, orgID, apiKeyID, tool)
}

func (c ruledCredentials) Credential(context.Context, int64, int64, catalog.Provider) (relay.Credential, error) {
	c.t.Error("looked up a provider key for a tool that isn't allowed")
	return relay.Credential{}, relay.ErrNoCredential
}

func TestForwardAsksTheKeysRulesFirst(t *testing.T) {
	broken := errors.New("database is down")
	for name, tc := range map[string]struct {
		allow    func(context.Context) error
		want     error
		recorded bool
	}{
		"not allowed": {func(context.Context) error { return &relay.ToolNotAllowedError{SendsOut: true} }, relay.ErrToolNotAllowed, true},
		"unreadable":  {func(context.Context) error { return broken }, broken, false},
		"too slow": {func(ctx context.Context) error {
			<-ctx.Done()
			return ctx.Err()
		}, relay.ErrBusy, false},
	} {
		t.Run(name, func(t *testing.T) {
			client, req, cred := fixture(t)
			credentials := ruledCredentials{cred, t, func(ctx context.Context, orgID, apiKeyID int64, tool catalog.Tool) error {
				if orgID != req.OrgID || apiKeyID != req.APIKeyID || tool.ID != req.ToolID {
					t.Errorf("asked about org %d, key %d, tool %s", orgID, apiKeyID, tool.ID)
				}
				return tc.allow(ctx)
			}}
			svc, _ := serverWithLimit(t, provider(), credentials, 1, func(http.ResponseWriter, *http.Request) {
				t.Error("the provider was called")
			})
			if name == "too slow" {
				svc.SetTestTimeouts(time.Second, 20*time.Millisecond)
			}
			_, err := svc.Forward(client.Context(), req)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
			if tc.recorded {
				assertRefused(t, client.Context(), svc, req, err, "not_allowed")
			}
			wantUsed(t, client, req.OrgID, 0, 0)
		})
	}
}

// A refused call gives its slot back, so a stuck agent can't block the others.
func TestARefusedCallFreesItsSlot(t *testing.T) {
	client, req, cred := fixture(t)
	refuse := true
	credentials := allowFunc{cred, func() error {
		if refuse {
			return &relay.ToolNotAllowedError{}
		}
		return nil
	}}
	svc, _ := serverWithLimit(t, provider(), credentials, 1, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"results":[]}`)
	})
	if _, err := svc.Forward(client.Context(), req); !errors.Is(err, relay.ErrToolNotAllowed) {
		t.Fatalf("error = %v, want ErrToolNotAllowed", err)
	}
	refuse = false
	if _, err := svc.Forward(client.Context(), req); err != nil {
		t.Errorf("the next call failed: %v", err)
	}
}

type allowFunc struct {
	fakeCredentials
	allow func() error
}

func (c allowFunc) Allow(context.Context, int64, int64, catalog.Tool) error { return c.allow() }
