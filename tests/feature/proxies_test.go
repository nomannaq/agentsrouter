package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

// Behind Cloudflare and a load balancer, every request arrives from the
// balancer with Cloudflare's edge last in X-Forwarded-For. With both trusted,
// each visitor gets their own failed-key bucket instead of sharing the edge's.
func TestTrustedProxiesGiveEachVisitorTheirOwnBucket(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"TRUSTED_PROXIES": "10.0.0.0/8, 173.245.48.0/20",
	}))
	balancer := client.WithIP("10.0.0.5")
	attacker := balancer.WithHeader("X-Forwarded-For", "203.0.113.7, 173.245.48.1")
	visitor := balancer.WithHeader("X-Forwarded-For", "198.51.100.9, 173.245.48.1")

	for range 10 {
		attacker.WithToken("not-a-key").GetJSON("/v1/key").AssertUnauthorized()
	}
	attacker.WithToken("not-a-key").GetJSON("/v1/key").AssertTooManyRequests()

	visitor.WithToken("not-a-key").GetJSON("/v1/key").AssertUnauthorized()
}

// A visitor who reaches the app directly can't pick their bucket with a
// forged X-Forwarded-For: the header is dropped and the socket address counts.
func TestForwardedForFromAnUntrustedPeerIsIgnored(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"TRUSTED_PROXIES": "10.0.0.0/8",
	}))
	direct := client.WithIP("203.0.113.7")

	for i := range 10 {
		forged := []string{"198.51.100.1", "198.51.100.2"}[i%2]
		direct.WithHeader("X-Forwarded-For", forged).WithToken("not-a-key").GetJSON("/v1/key").AssertUnauthorized()
	}
	direct.WithHeader("X-Forwarded-For", "198.51.100.3").WithToken("not-a-key").GetJSON("/v1/key").AssertTooManyRequests()
}
