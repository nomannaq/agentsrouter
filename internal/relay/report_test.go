package relay

import (
	"context"
	"errors"
	"testing"
	"time"

	"app/internal/catalog"
)

type useReporter struct {
	Credentials
	calls int
	fail  bool
}

func (r *useReporter) ReportUse(_ context.Context, _ int64, _ Credential, _ catalog.KeyStatus) error {
	r.calls++
	if r.fail {
		return errors.New("report unavailable")
	}
	return nil
}

func TestReportUseThrottlesSuccessfulReports(t *testing.T) {
	reporter := &useReporter{fail: true}
	s := New(nil, reporter, nil, nil, 1)
	req := ForwardRequest{OrgID: 1}
	cred := Credential{ID: 1, Revision: 1}
	for _, step := range []struct {
		name         string
		revision     int64
		status       catalog.KeyStatus
		fail, expire bool
		want         int
	}{
		{"failed report", 1, catalog.KeyValid, true, false, 1},
		{"retry after failure", 1, catalog.KeyValid, false, false, 2},
		{"same status and revision", 1, catalog.KeyValid, false, false, 2},
		{"one minute later", 1, catalog.KeyValid, false, true, 3},
		{"new revision", 2, catalog.KeyValid, false, false, 4},
		{"new status", 2, catalog.KeyUnknown, false, false, 5},
		{"rejected", 2, catalog.KeyRejected, false, false, 6},
		{"rejected again", 2, catalog.KeyRejected, false, false, 7},
	} {
		t.Run(step.name, func(t *testing.T) {
			reporter.fail = step.fail
			cred.Revision = step.revision
			if step.expire {
				s.keyUses[credentialKey{id: cred.ID}].at = time.Now().Add(-time.Minute)
			}
			s.reportUse(t.Context(), req, cred, step.status)
			if reporter.calls != step.want {
				t.Errorf("total report attempts = %d, want %d", reporter.calls, step.want)
			}
		})
	}
}

func TestConcurrentReportsShareLastSuccess(t *testing.T) {
	reporter := &useReporter{}
	s := New(nil, reporter, nil, nil, 1)
	for range 16 {
		s.reports.Go(func() {
			s.reportUse(t.Context(), ForwardRequest{OrgID: 1}, Credential{ID: 1, Revision: 1}, catalog.KeyValid)
		})
	}
	s.wait()
	if reporter.calls != 1 {
		t.Errorf("total report attempts = %d, want 1", reporter.calls)
	}
}

func TestReportUseSkipsWhileAReportIsInFlight(t *testing.T) {
	reporter := &useReporter{}
	s := New(nil, reporter, nil, nil, 1)
	cred := Credential{ID: 1, Revision: 1}
	s.keyUses[credentialKey{id: cred.ID}] = &keyUse{}
	s.keyUses[credentialKey{id: cred.ID}].mu.Lock() // a report is in flight
	done := make(chan struct{})
	go func() {
		s.reportUse(t.Context(), ForwardRequest{OrgID: 1}, cred, catalog.KeyValid)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("a valid report waited for the one in flight")
	}
	rejected := make(chan struct{})
	go func() {
		s.reportUse(t.Context(), ForwardRequest{OrgID: 1}, cred, catalog.KeyRejected)
		close(rejected)
	}()
	select {
	case <-rejected:
		t.Fatal("a rejection skipped the report in flight instead of waiting")
	case <-time.After(50 * time.Millisecond):
	}
	s.keyUses[credentialKey{id: cred.ID}].mu.Unlock()
	<-rejected
	if reporter.calls != 1 {
		t.Errorf("report attempts = %d, want 1 (the rejection)", reporter.calls)
	}
}
