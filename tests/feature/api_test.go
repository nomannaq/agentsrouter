package feature_test

import (
	"testing"

	"app/tests"
)

func TestHealth(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/v1/health").AssertOK().AssertJSON(map[string]string{"status": "ok"})
}
