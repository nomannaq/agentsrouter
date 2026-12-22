package mcp

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"

	"app/handlers/api"
)

// The context has no app, so asking the database would panic.
func TestTheRestOfALargeBatchIsRefusedWithoutTheDatabase(t *testing.T) {
	handled := new(atomic.Int64)
	handled.Store(api.RequestsPerMinute)
	err := countBatched(context.WithValue(t.Context(), messagesKey{}, handled))

	var refused *jsonrpc.Error
	if !errors.As(err, &refused) || refused.Code != codeRateLimited {
		t.Errorf("message %d = %v, want it refused", api.RequestsPerMinute+1, err)
	}
}
