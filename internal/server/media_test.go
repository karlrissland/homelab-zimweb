package server

import (
	"strings"
	"testing"
)

func TestMediaPolicy(t *testing.T) {
	for _, value := range []string{"text/html; charset=utf-8", "APPLICATION/PDF", "text/plain",
		"application/json", "text/xml", "application/xhtml+xml", "image/svg+xml", "audio/mpeg",
		"video/mp4", "text/css", "application/javascript", "application/wasm", "font/woff2",
		"application/font-woff", "application/x-font-ttf"} {
		download, err := Download(value)
		if err != nil || download {
			t.Fatalf("native resource became download: %s", value)
		}
	}
	for _, value := range []string{"application/epub+zip", "application/octet-stream", "application/x-unknown"} {
		if download, err := Download(value); err != nil || !download {
			t.Fatalf("download MIME not recognized: %s", value)
		}
	}
	for _, value := range []string{"", "not a MIME", "text/html; invalid"} {
		if _, err := Download(value); err == nil {
			t.Fatal("invalid MIME accepted")
		}
	}
	header := disposition("/books/\u03b1\r\n.epub")
	if strings.ContainsAny(header, "\r\n") || !strings.Contains(header, "filename*=") {
		t.Fatalf("unsafe/unusable filename: %q", header)
	}
}
