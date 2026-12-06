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

func TestSearchGenerationAndAvailability(t *testing.T) {
	session, err := NewSession(time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	fp := archive.Fingerprint{UUID: "00000000000000000000000000000001", Length: 100}
	session.Observe(archive.Response{Fingerprint: fp, Main: archive.Main{Status: "missing"}})
	session.ReaderStarted()
	restart := false
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if restart {
			session.ReaderStarted()
		}
		w.Header().Set("Content-Type", "application/xml")
		fmt.Fprint(w, `<rss><channel/></rss>`)
	}))
	defer backend.Close()
	session.Ready("/content/book", backend.URL)
	process := NewProcess(config.Config{}, nil, session)
	page, err := process.Search(context.Background(), "original", 0)
	if err != nil || page.State != "zero-matches" || session.Snapshot().SearchCapability != "available" {
		t.Fatal("availability not bound to reader")
	}
	restart = true
	if _, err := process.Search(context.Background(), "original", 0); err == nil {
		t.Fatal("stale result accepted")
	}
	if session.Snapshot().SearchCapability != "unknown" {
		t.Fatal("reader restart retained search state")
	}
	if _, err := process.Search(context.Background(), "original", 0); err == nil {
		t.Fatal("unready search accepted")
	}
}
