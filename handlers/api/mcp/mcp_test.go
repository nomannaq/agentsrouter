package mcp

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"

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

// The context has no app, so reporting an error would panic.
func TestAClientHangingUpIsNotReported(t *testing.T) {
	ctx, hangUp := context.WithCancel(t.Context())
	tool := handle(func(ctx context.Context, _ struct{}) (*mcp.CallToolResult, error) {
		hangUp()
		return nil, fmt.Errorf("query: %w", ctx.Err())
	})
	request := &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: "search_tools"}}
	if result, err := tool(ctx, request); err != nil || !result.IsError {
		t.Errorf("result = %+v, error %v", result, err)
	}
}
