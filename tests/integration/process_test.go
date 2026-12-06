package integration

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"homelab-zimweb/internal/archive"
	"homelab-zimweb/internal/config"
	"homelab-zimweb/internal/supervisor"
)

func startReader(t *testing.T, path string) (*supervisor.Process, *supervisor.Session, *archive.Helper) {
	t.Helper()
	binary := os.Getenv("ZIMWEB_TEST_HELPER")
	if binary == "" {
		t.Skip("native checks require the Linux integration image")
	}
	helper := archive.NewHelper(binary, path, 5*time.Second)
	c := config.Config{ArchivePath: path, KiwixBinary: "/usr/local/bin/kiwix-serve", Threads: 4,
		ProbeTimeout: 5 * time.Second, ProbeInterval: 15 * time.Second}
	session, err := supervisor.NewSession(c.ProbeInterval + c.ProbeTimeout)
	if err != nil {
		t.Fatal(err)
	}
	p := supervisor.NewProcess(c, helper, session)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := p.Stop(ctx); err != nil {
			t.Error(err)
		}
		helper.Close()
	})
	if err := p.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Timeout: time.Second}
	deadline := time.Now().Add(5 * time.Second)
	for {
		response, err := client.Get(p.Origin() + "/catalog/v2/entries")
		if err == nil {
			response.Body.Close()
			if response.StatusCode == 200 {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("reader catalog did not become available: %v", err)
		}
		time.Sleep(20 * time.Millisecond)
	}
	return p, session, helper
}

func TestReaderStartWithNativeProbe(t *testing.T) {
	for _, fixture := range []string{"main", "fallback", "empty", "legacy"} {
		t.Run(fixture, func(t *testing.T) {
			p, session, _ := startReader(t, filepath.Join(os.Getenv("ZIMWEB_TEST_FIXTURES"), fixture+".zim"))
			if session.Snapshot().Fingerprint == nil || session.Snapshot().ReaderGeneration != 1 {
				t.Fatal("reader startup did not retain source/generation")
			}
			if err := p.Start(context.Background()); err == nil {
				t.Fatal("second reader admitted")
			}
		})
	}
}
