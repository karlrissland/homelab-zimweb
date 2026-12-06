package supervisor

import (
	"testing"
	"time"

	"homelab-zimweb/internal/archive"
)

func TestSessionReplacementAndRestart(t *testing.T) {
	s, err := NewSession(time.Second)
	if err != nil {
		t.Fatal(err)
	}
	r := archive.Response{Fingerprint: archive.Fingerprint{UUID: "00000000000000000000000000000001", Length: 100}, Main: archive.Main{Status: "missing"}}
	if err := s.Observe(r); err != nil {
		t.Fatal(err)
	}
	s.ReaderStarted()
	s.Ready("/content/archive", "http://127.0.0.1:1234")
	if s.Snapshot().State != "ready" {
		t.Fatal("missing main prevented readiness")
	}
	r.Fingerprint.Inode = 999
	if err := s.Observe(r); err != nil {
		t.Fatal("NFS remount rejected")
	}
	r.Fingerprint.UUID = "00000000000000000000000000000002"
	if err := s.Observe(r); err == nil {
		t.Fatal("replacement accepted")
	}
	s.ReaderStarted()
	s.Ready("/content/archive", "http://127.0.0.1:1234")
	if s.Snapshot().State != "replacement-required" {
		t.Fatal("reader restart removed replacement latch")
	}
	next, err := NewSession(time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := next.Observe(r); err != nil || next.Snapshot().Generation == s.Snapshot().Generation {
		t.Fatal("full restart was not fresh")
	}
}
