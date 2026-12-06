package supervisor

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"homelab-zimweb/internal/archive"
	"homelab-zimweb/internal/config"
)

type recoveryReader struct {
	session        *Session
	origin         string
	alive, blocked bool
	starts         int
	fail           error
}

func (r *recoveryReader) Alive() bool    { return r.alive }
func (r *recoveryReader) Origin() string { return r.origin }
func (r *recoveryReader) Start(context.Context) error {
	if r.alive {
		return fmt.Errorf("duplicate reader")
	}
	if r.fail != nil {
		return r.fail
	}
	r.starts++
	r.alive = true
	r.session.Observe(archive.Response{Fingerprint: archive.Fingerprint{UUID: "00000000000000000000000000000001", Length: 100}, Main: archive.Main{Status: "missing"}})
	r.session.ReaderStarted()
	return nil
}
func (r *recoveryReader) Verify(context.Context) error {
	if r.fail != nil {
		return r.fail
	}
	r.session.Observe(archive.Response{Fingerprint: *r.session.Snapshot().Fingerprint, Main: archive.Main{Status: "missing"}})
	r.session.Ready("/content/book", r.origin)
	return nil
}
func (r *recoveryReader) Stop(ctx context.Context) error {
	if r.blocked {
		<-ctx.Done()
		return ctx.Err()
	}
	r.alive = false
	return nil
}

func TestRecoverySameArchiveAndReplacementLatch(t *testing.T) {
	session, err := NewSession(time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<feed><entry><id>urn:uuid:00000000000000000000000000000001</id><link type="text/html" href="/content/book"/></entry></feed>`)
	}))
	defer backend.Close()
	reader := &recoveryReader{session: session, origin: backend.URL, fail: &archive.OperationError{Code: "missing-archive"}}
	controller := NewRecovery(config.Config{ProbeTimeout: 30 * time.Millisecond, ProbeInterval: time.Second}, reader, session)
	if controller.Attempt(context.Background()) == nil || session.Snapshot().State != "recovering" {
		t.Fatal("missing source did not withdraw readiness")
	}
	reader.fail = nil
	if err := controller.Attempt(context.Background()); err != nil || session.Snapshot().State != "ready" {
		t.Fatalf("restoration failed: %v", err)
	}
	generation := session.Snapshot().Generation
	reader.fail = &archive.OperationError{Code: "source-unavailable"}
	if controller.Attempt(context.Background()) == nil || reader.alive {
		t.Fatal("lost source remained active")
	}
	reader.fail = nil
	if err := controller.Attempt(context.Background()); err != nil || reader.starts != 2 || session.Snapshot().Generation != generation {
		t.Fatal("same-archive recovery did not preserve instance")
	}
	for _, code := range []string{"source-changed", "invalid-archive"} {
		reader.fail = &archive.OperationError{Code: code}
		if controller.Attempt(context.Background()) == nil || session.Snapshot().State != "recovering" {
			t.Fatal("inconsistent source access prevented same-archive retry")
		}
		reader.fail = nil
		if err := controller.Attempt(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	starts := reader.starts
	session.Failure("replacement-required")
	if controller.Attempt(context.Background()) == nil || reader.starts != starts || reader.alive || session.Snapshot().State != "replacement-required" {
		t.Fatal("replacement was reopened")
	}
}

func TestRecoveryRetainsBlockedChild(t *testing.T) {
	session, err := NewSession(time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	reader := &recoveryReader{session: session, alive: true, blocked: true}
	controller := NewRecovery(config.Config{ProbeTimeout: 10 * time.Millisecond}, reader, session)
	if controller.Attempt(context.Background()) == nil || !reader.alive || reader.starts != 0 {
		t.Fatal("stuck reader replaced")
	}
	if controller.Attempt(context.Background()) == nil || reader.starts != 0 {
		t.Fatal("duplicate spawned behind stuck reader")
	}
}
