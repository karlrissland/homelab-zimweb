package integration

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"homelab-zimweb/internal/archive"
	"homelab-zimweb/internal/config"
	"homelab-zimweb/internal/server"
	"homelab-zimweb/internal/supervisor"
)

func TestFourReaderFixture(t *testing.T) {
	exerciseReaders(t, filepath.Join(os.Getenv("ZIMWEB_TEST_FIXTURES"), "main.zim"), false, 100*time.Millisecond)
}

func TestFourReaderWitness(t *testing.T) {
	if os.Getenv("ZIMWEB_TEST_LONG_RUN") != "1" {
		t.Skip("ten-minute witness exercise requires explicit long-run opt-in")
	}
	path := os.Getenv("ZIMWEB_TEST_INDEXED_ARCHIVE")
	if path == "" {
		t.Skip("read-only indexed witness not configured")
	}
	exerciseReaders(t, path, true, 10*time.Minute)
}

func exerciseReaders(t *testing.T, path string, indexed bool, duration time.Duration) {
	t.Helper()
	p, session, helper := startReader(t, path)
	ctx, cancel := context.WithCancel(context.Background())
	if err := p.Verify(ctx); err != nil {
		cancel()
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		supervisor.NewRecovery(config.Config{ProbeInterval: 15 * time.Second, ProbeTimeout: 5 * time.Second}, p, session).Run(ctx)
	}()
	defer func() { cancel(); <-done }()
	before := *session.Snapshot().Fingerprint
	reader := httptest.NewServer(server.NewReader(session, helper))
	defer reader.Close()
	client := &http.Client{Timeout: 30 * time.Second}
	type target struct{ path, title, digest string }
	targets := make([]target, 0, 10)
	if indexed {
		seen := make(map[string]bool)
		titles := make(map[string]bool)
		for offset := uint64(0); offset < 100 && len(targets) < 10; offset += 20 {
			page, err := p.Search(ctx, "Hamlet", offset)
			if err != nil {
				t.Fatal(err)
			}
			for _, row := range page.Rows {
				u, err := url.Parse(row.URL)
				if err != nil {
					t.Fatal(err)
				}
				path := (&url.URL{Path: u.Path, RawPath: u.RawPath}).String()
				title := strings.ToLower(strings.TrimSpace(row.Title))
				if !seen[path] && title != "" && !titles[title] {
					targets = append(targets, target{path: path, title: row.Title})
					seen[path], titles[title] = true, true
				}
				if len(targets) == 10 {
					break
				}
			}
		}
	} else {
		for i := 0; i < 10; i++ {
			path := archive.EntryURL(fmt.Sprintf("pages/%d.html", i))
			targets = append(targets, target{path: path, title: fmt.Sprintf("Original page %d", i)})
		}
	}
	if len(targets) != 10 {
		t.Fatal("ten distinct readable entry targets unavailable")
	}
	read := func(address string) (string, error) {
		request, err := http.NewRequestWithContext(ctx, "GET", address, nil)
		if err != nil {
			return "", err
		}
		request.Header.Set("Accept-Encoding", "identity")
		response, err := client.Do(request)
		if err != nil {
			return "", err
		}
		defer response.Body.Close()
		media, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
		if err != nil || response.StatusCode != 200 || (media != "text/html" && media != "application/xhtml+xml" && media != "text/plain") {
			return "", fmt.Errorf("unexpected readable-entry status/type: %d %q", response.StatusCode, media)
		}
		hash := sha256.New()
		n, err := io.Copy(hash, response.Body)
		if err != nil {
			return "", err
		}
		if n == 0 {
			return "", fmt.Errorf("empty book response")
		}
		return fmt.Sprintf("%x", hash.Sum(nil)), nil
	}
	digests := make(map[string]bool)
	for i := range targets {
		digest, err := read(p.Origin() + session.Snapshot().PrivatePrefix + targets[i].path)
		if err != nil {
			t.Fatal(err)
		}
		if digests[digest] {
			t.Fatal("distinct entry targets do not identify distinct content")
		}
		targets[i].digest, digests[digest] = digest, true
		t.Logf("book sample: title=%q path=%s sha256=%s", targets[i].title, targets[i].path, digest)
	}
	var counts [4]int
	var wg sync.WaitGroup
	start := time.Now()
	for id := 0; id < 4; id++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for action := 0; action < 15; action++ {
				timer := time.NewTimer(max(time.Until(start.Add(time.Duration(action)*duration/15)), 0))
				select {
				case <-ctx.Done():
					timer.Stop()
					return
				case <-timer.C:
				}
				target := targets[(action+id)%len(targets)]
				digest, err := read(reader.URL + target.path)
				if err != nil || digest != target.digest {
					t.Errorf("reader=%d action=%d path=%s err=%v digest=%s expected=%s", id+1, action+1, target.path, err, digest, target.digest)
					continue
				}
				counts[id]++
			}
		}(id)
	}
	wg.Wait()
	timer := time.NewTimer(max(time.Until(start.Add(duration)), 0))
	select {
	case <-ctx.Done():
		timer.Stop()
		t.Fatal(ctx.Err())
	case <-timer.C:
	}
	for id, count := range counts {
		if count < 10 {
			t.Errorf("reader %d completed only %d actions", id+1, count)
		}
	}
	after, err := helper.Do(ctx, archive.Request{Operation: "probe", Expected: &before})
	if err != nil || after.Fingerprint != before {
		t.Fatalf("source changed during exercise: %v", err)
	}
	t.Logf("four-reader exercise: duration=%s completed=%v unexpected failures recorded above; bodies streamed and compared to native SHA-256 baselines", time.Since(start), counts)
}
