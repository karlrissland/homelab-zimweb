package server

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"homelab-zimweb/internal/archive"
	"homelab-zimweb/internal/supervisor"
)

func readySession(t *testing.T, origin string) *supervisor.Session {
	t.Helper()
	s, err := supervisor.NewSession(time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Observe(archive.Response{Fingerprint: archive.Fingerprint{UUID: "00000000000000000000000000000001", Length: 100}, Main: archive.Main{Status: "missing"}}); err != nil {
		t.Fatal(err)
	}
	s.ReaderStarted()
	s.Ready("/content/selected", origin)
	return s
}

func TestProxyPreservesArchiveAddresses(t *testing.T) {
	for _, address := range []string{
		"/space%20name.txt?q=a%2Fb", "/%CE%B1.txt", "/percent%25name.txt",
		"/a%2Fb/", "/_dl", "/healthz", "/search", "/content", "/assets/style.css",
	} {
		t.Run(address, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.RequestURI != "/content/selected"+address {
					t.Errorf("address changed: %s", r.RequestURI)
				}
				w.Header().Set("Content-Type", "text/plain")
				w.Write([]byte("archived bytes"))
			}))
			defer upstream.Close()
			handler := NewReader(readySession(t, upstream.URL), nil)
			request := httptest.NewRequest("GET", address, nil)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != 200 || response.Body.String() != "archived bytes" || response.Header().Get("Set-Cookie") != "" {
				t.Fatalf("incorrect reader response: %d %s", response.Code, response.Body.String())
			}
		})
	}
}

func TestProxyRejectsUnreadyAndUnsafeRedirects(t *testing.T) {
	s, _ := supervisor.NewSession(time.Minute)
	response := httptest.NewRecorder()
	NewReader(s, nil).ServeHTTP(response, httptest.NewRequest("GET", "/page.html", nil))
	if response.Code != 503 {
		t.Fatal("unready content served")
	}

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "/catalog/v2/entries")
		w.WriteHeader(302)
	}))
	defer upstream.Close()
	response = httptest.NewRecorder()
	NewReader(readySession(t, upstream.URL), nil).ServeHTTP(response, httptest.NewRequest("GET", "/redirect", nil))
	if response.Code != 502 || response.Header().Get("Location") != "" {
		t.Fatal("private endpoint redirect leaked")
	}
}

func TestProxyWireEncodingAndInvalidMIME(t *testing.T) {
	var body bytes.Buffer
	writer := gzip.NewWriter(&body)
	writer.Write([]byte("original encoded text"))
	writer.Close()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/content/selected/invalid" {
			w.Header().Set("Content-Type", "invalid MIME header")
			w.Write([]byte("must not become an attachment"))
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("Content-Encoding", "gzip")
		w.Write(body.Bytes())
	}))
	defer upstream.Close()
	reader := httptest.NewServer(NewReader(readySession(t, upstream.URL), nil))
	defer reader.Close()
	client := &http.Client{Transport: &http.Transport{DisableCompression: true}}
	response, err := client.Get(reader.URL + "/encoded")
	if err != nil {
		t.Fatal(err)
	}
	wire, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil || !bytes.Equal(wire, body.Bytes()) || response.Header.Get("Content-Encoding") != "gzip" {
		t.Fatal("proxy altered native wire encoding")
	}
	response, err = client.Get(reader.URL + "/invalid")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 502 || response.Header.Get("Content-Disposition") != "" {
		t.Fatal("invalid upstream MIME accepted")
	}
}
