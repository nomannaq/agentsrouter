package relay

import (
	"strconv"
	"testing"

	"app/internal/catalog"
)

func TestCallKeyStatus(t *testing.T) {
	for _, tc := range []struct {
		status int
		want   catalog.KeyStatus
	}{
		{200, catalog.KeyValid},
		{204, catalog.KeyValid},
		{299, catalog.KeyValid},
		{301, catalog.KeyUnknown},
		{400, catalog.KeyUnknown},
		{401, catalog.KeyRejected},
		{403, catalog.KeyUnknown},
		{404, catalog.KeyUnknown},
		{429, catalog.KeyUnknown},
		{500, catalog.KeyUnknown},
	} {
		t.Run(strconv.Itoa(tc.status), func(t *testing.T) {
			if got := callKeyStatus(tc.status); got != tc.want {
				t.Errorf("key status = %s, want %s", got, tc.want)
			}
		})
	}
}
