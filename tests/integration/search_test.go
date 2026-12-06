package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"homelab-zimweb/internal/archive"
	"homelab-zimweb/internal/server"
)

func searchReader(t *testing.T, path string, query string, indexed bool) {
	t.Helper()
	p, session, helper := startReader(t, path)
	prefix, err := archive.Discover(context.Background(), p.Origin(), *session.Snapshot().Fingerprint, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	session.Ready(prefix, p.Origin())
	page, err := p.Search(context.Background(), query, 0)
	if err != nil {
		t.Fatal(err)
	}
	reader := httptest.NewServer(server.NewReader(session, helper))
	defer reader.Close()
	client := &http.Client{Timeout: 10 * time.Second}
	if !indexed {
		if page.State != "unavailable" || session.Snapshot().SearchCapability != "unavailable" || session.Snapshot().State != "ready" {
			t.Fatal("index absence affected content health")
		}
		for _, path := range []string{"/", "/page.html", "/search"} {
			r, err := client.Get(reader.URL + path)
			if err != nil {
				t.Fatal(err)
			}
			r.Body.Close()
			if r.StatusCode != 200 {
				t.Fatal("healthy indexless content/fallback became unavailable")
			}
		}
		return
	}
	if page.State != "matches" || len(page.Rows) == 0 || len(page.Rows) > 20 || session.Snapshot().SearchCapability != "available" {
		t.Fatalf("indexed matches not accepted: %+v", page)
	}
	r, err := client.Get(reader.URL + page.Rows[0].URL)
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != 200 {
		t.Fatalf("verified result URL failed: %d", r.StatusCode)
	}
	zero, err := p.Search(context.Background(), "zimweboriginalwitnessnomatchf32aef91", 0)
	if err != nil || zero.State != "zero-matches" || session.Snapshot().SearchCapability != "available" {
		t.Fatal("indexed zero matches became absent index")
	}
	t.Logf("indexed archive: query=%q rows=%d total=%q first=%s title=%q", query, len(page.Rows), page.EstimatedTotal, page.Rows[0].URL, strings.TrimSpace(page.Rows[0].Title))
}

func TestIndexlessEmbeddedSearch(t *testing.T) {
	searchReader(t, filepath.Join(os.Getenv("ZIMWEB_TEST_FIXTURES"), "fallback.zim"), "original", false)
}

func TestEmbeddedSearchWitness(t *testing.T) {
	path := os.Getenv("ZIMWEB_TEST_INDEXED_ARCHIVE")
	if path == "" {
		t.Skip("read-only indexed witness not configured")
	}
	searchReader(t, path, "Hamlet", true)
}
