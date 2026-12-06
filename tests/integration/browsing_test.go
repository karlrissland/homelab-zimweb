package integration

import (
	"context"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"homelab-zimweb/internal/archive"
	"homelab-zimweb/internal/server"
)

func TestNativeBrowsing(t *testing.T) {
	for _, fixture := range []string{"main", "fallback", "non-html", "looping-main", "unreadable-main", "empty", "legacy", "legacy-filtered"} {
		t.Run(fixture, func(t *testing.T) {
			p, session, helper := startReader(t, filepath.Join(os.Getenv("ZIMWEB_TEST_FIXTURES"), fixture+".zim"))
			prefix, err := archive.Discover(context.Background(), p.Origin(), *session.Snapshot().Fingerprint, time.Second)
			if err != nil {
				t.Fatal(err)
			}
			session.Ready(prefix, p.Origin())
			reader := httptest.NewServer(server.NewReader(session, helper))
			defer reader.Close()
			client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
			get := func(path string) (*http.Response, string) {
				t.Helper()
				r, err := client.Get(reader.URL + path)
				if err != nil {
					t.Fatal(err)
				}
				b, err := io.ReadAll(r.Body)
				r.Body.Close()
				if err != nil {
					t.Fatal(err)
				}
				return r, string(b)
			}
			r, body := get("/")
			if fixture == "legacy" || fixture == "legacy-filtered" {
				if r.StatusCode != 302 || r.Header.Get("Location") != "/A/page.html" {
					t.Fatal("legacy main path changed")
				}
				session.MainFailed()
				r, body = get("/")
			}
			if fixture == "main" {
				if r.StatusCode != 302 || r.Header.Get("Location") != "/Home" {
					t.Fatal("main navigation changed")
				}
				return
			}
			if r.StatusCode != 200 || !strings.Contains(body, "<html") {
				t.Fatalf("fallback: %d %s", r.StatusCode, body)
			}
			if fixture == "empty" {
				if !strings.Contains(body, "No browsable content") || session.Snapshot().State != "ready" {
					t.Fatal("empty archive became unavailable")
				}
				return
			}
			if fixture == "legacy" || fixture == "legacy-filtered" {
				if !strings.Contains(body, "/A/page.html") || strings.Contains(body, "/M/Title") {
					t.Fatal("legacy paths/filtering changed")
				}
			} else {
				if !strings.Contains(body, "&lt;script&gt;") || strings.Contains(body, "<script>alert(1)") {
					t.Fatal("unescaped native title")
				}
				for _, path := range []string{"page.html", "pages/0.html", "assets/style.css", "book.epub", "space name.txt", "percent%name.txt", "\u03b1.txt", "search"} {
					r, _ := get(archive.EntryURL(path))
					if r.StatusCode != 200 {
						t.Fatalf("%s: %d", path, r.StatusCode)
					}
					if path == "book.epub" && !strings.HasPrefix(r.Header.Get("Content-Disposition"), "attachment") {
						t.Fatal("listed file did not download")
					}
				}
			}
			if fixture == "unreadable-main" {
				r, _ := get("/Home")
				if r.StatusCode < 500 || r.Header.Get("Content-Disposition") != "" {
					t.Fatal("corrupt payload became successful content")
				}
			}
			next := regexp.MustCompile(`href="(\?cursor=[^"]+)"`).FindStringSubmatch(body)
			if fixture != "legacy" {
				if len(next) != 2 {
					t.Fatal("bounded Next link absent")
				}
				r, nextBody := get("/" + html.UnescapeString(next[1]))
				if r.StatusCode != 200 {
					t.Fatal("Next failed")
				}
				if fixture == "legacy-filtered" && (!strings.Contains(nextBody, "?cursor=") || !strings.Contains(nextBody, "No entries in this window")) {
					t.Fatal("filtered page lost Next")
				}
			}
			r, _ = get("/?cursor=malformed")
			if r.StatusCode != 400 {
				t.Fatal("malformed cursor accepted")
			}
			var wg sync.WaitGroup
			for i := 0; i < 4; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					r, err := client.Get(reader.URL + "/")
					if err != nil {
						t.Error(err)
						return
					}
					io.Copy(io.Discard, r.Body)
					r.Body.Close()
					if r.StatusCode != 200 {
						t.Errorf("normal concurrent fallback: %d", r.StatusCode)
					}
				}()
			}
			wg.Wait()
		})
	}
}
