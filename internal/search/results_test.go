package search

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSearchRequestDeadline(t *testing.T) {
	client := NewClient()
	client.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		deadline, ok := r.Context().Deadline()
		remaining := time.Until(deadline)
		if !ok || remaining > 30*time.Second || remaining < 29*time.Second {
			t.Fatal("fixed request deadline missing")
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/xml"}}, Body: io.NopCloser(strings.NewReader(rss("")))}, nil
	})
	if _, err := client.Search(context.Background(), request("http://127.0.0.1:8999")); err != nil {
		t.Fatal(err)
	}
}

func TestSearchRejectsUntrustedAndUnboundedResults(t *testing.T) {
	item := `<item><title>&lt;script&gt;not markup&lt;/script&gt;</title><link>/content/book/page.html</link></item>`
	for _, body := range []string{
		rss(strings.Repeat(item, 21)), strings.Repeat("x", (1<<20)+1), `<rss><channel>`,
		`<html><channel/></html>`, `<rss/>`, rss("") + `<extra/>`,
		rss(strings.Replace(item, "/content/book/page.html", "/content/other/page.html", 1)),
		rss(strings.Replace(item, "/content/book/page.html", "https://external.test/content/book/page.html", 1)),
		rss(strings.Replace(item, "/content/book/page.html", "javascript:/content/book/page.html", 1)),
	} {
		backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/xml")
			fmt.Fprint(w, body)
		}))
		_, err := NewClient().Search(context.Background(), request(backend.URL))
		backend.Close()
		if err == nil {
			t.Fatal("unsafe/oversized result accepted")
		}
	}
}
