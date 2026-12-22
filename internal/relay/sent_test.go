package relay

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// A call must count as sent before its first byte leaves. Any later signal can
// come after Do has already returned to a caller who hung up.
func TestSentIsSetBeforeWriting(t *testing.T) {
	var sent atomic.Bool
	req := httptest.NewRequestWithContext(traceSent(t.Context(), &sent), http.MethodPost, "http://provider.test/", nil)
	req.RequestURI = ""
	transport := &http.Transport{DialContext: func(context.Context, string, string) (net.Conn, error) {
		return watchedConn{t: t, sent: &sent}, nil
	}}
	_, _ = transport.RoundTrip(req) //nolint:bodyclose // The connection fails, so there is no body.
	if !sent.Load() {
		t.Error("the request was written but not marked as sent")
	}
}

type watchedConn struct {
	net.Conn
	t    *testing.T
	sent *atomic.Bool
}

func (c watchedConn) Write([]byte) (int, error) {
	if !c.sent.Load() {
		c.t.Error("bytes left before the call was marked as sent")
	}
	return 0, net.ErrClosed
}

func (c watchedConn) Read([]byte) (int, error) { return 0, net.ErrClosed }
func (c watchedConn) Close() error             { return nil }
