package integration

import (
	"context"
	"io"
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

func TestNativeReading(t *testing.T) {
	p, session, helper := startReader(t, filepath.Join(os.Getenv("ZIMWEB_TEST_FIXTURES"), "main.zim"))
	prefix, err := archive.Discover(context.Background(), p.Origin(), *session.Snapshot().Fingerprint, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	session.Ready(prefix, p.Origin())
	reader := httptest.NewServer(server.NewReader(session, helper))
	defer reader.Close()
	client := &http.Client{Timeout: 5 * time.Second}
	for _, path := range []string{"page.html", "assets/style.css", "assets/image.svg", "redirect", "healthz", "search", "_dl"} {
		response, err := client.Get(reader.URL + "/" + path)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != 200 {
			t.Fatalf("%s: %d", path, response.StatusCode)
		}
	}
	for _, file := range []string{"book.epub", "unknown.bin"} {
		response, err := client.Get(reader.URL + "/" + file)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(response.Body)
		response.Body.Close()
		expected, readErr := os.ReadFile(filepath.Join("..", "fixtures", "source", file))
		if err != nil || readErr != nil || string(body) != string(expected) || !strings.HasPrefix(response.Header.Get("Content-Disposition"), "attachment") {
			t.Fatalf("download bytes/headers changed: %s", file)
		}
		head, err := client.Head(reader.URL + "/" + file)
		if err != nil {
			t.Fatal(err)
		}
		head.Body.Close()
		if head.StatusCode != 200 || head.ContentLength != int64(len(expected)) || head.Header.Get("Content-Disposition") == "" {
			t.Fatal("HEAD download metadata changed")
		}
		request, _ := http.NewRequest("GET", reader.URL+"/"+file, nil)
		request.Header.Set("Range", "bytes=0-15")
		part, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		body, err = io.ReadAll(part.Body)
		part.Body.Close()
		if err != nil || part.StatusCode != 206 || string(body) != string(expected[:16]) {
			t.Fatal("range bytes changed")
		}
		request, _ = http.NewRequest("GET", reader.URL+"/"+file, nil)
		request.Header.Set("Range", "bytes=999999999-")
		outside, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		outside.Body.Close()
		if outside.StatusCode != 416 || outside.Header.Get("Content-Disposition") != "" {
			t.Fatal("invalid range became successful download")
		}
		etag := response.Header.Get("ETag")
		if etag == "" {
			t.Fatal("native ETag was lost")
		}
		request, _ = http.NewRequest("GET", reader.URL+"/"+file, nil)
		request.Header.Set("If-None-Match", etag)
		cached, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		cached.Body.Close()
		if cached.StatusCode != 304 {
			t.Fatalf("conditional response changed: %d", cached.StatusCode)
		}
	}
	for _, path := range []string{"missing-entry", "loop-a"} {
		response, err := client.Get(reader.URL + "/" + path)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		want := 404
		if path == "loop-a" {
			want = 500
		}
		if response.StatusCode != want || response.Header.Get("Content-Disposition") != "" {
			t.Fatal("missing/loop entry became successful download")
		}
	}
}
