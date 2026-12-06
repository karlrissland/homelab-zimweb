package search

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func request(origin string) Request {
	return Request{Origin: origin, Prefix: "/content/book", Query: " Hamlet ", Generation: "instance", ReaderGeneration: 1}
}

func rss(items string) string {
	return `<rss version="2.0"><channel><totalResults>14,884</totalResults>` + items + `</channel></rss>`
}

func TestSearchClientContract(t *testing.T) {
	body, status := rss(`<item><title>Original &amp; title</title><link>/content/book/space%20name.html#section</link><description>&lt;b&gt;Hamlet&lt;/b&gt; &amp;amp; original</description></item>`), 200
	calls := 0
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		q := r.URL.Query()
		if r.URL.Path != "/search" || q.Get("content") != "book" || q.Get("pattern") != "Hamlet" ||
			q.Get("format") != "xml" || q.Get("start") != "0" || q.Get("pageLength") != "20" || len(q) != 5 {
			t.Error("fixed selected-archive parameters changed")
		}
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	defer backend.Close()
	client := NewClient()
	r := request(backend.URL)
	page, err := client.Search(context.Background(), r)
	if err != nil || page.State != "matches" || len(page.Rows) != 1 || page.Rows[0].URL != "/space%20name.html#section" ||
		page.Rows[0].Snippet != "Hamlet & original" || page.Rows[0].Title != "Original & title" || page.EstimatedTotal != "14,884" {
		t.Fatalf("bounded results: %+v %v", page, err)
	}
	body = rss("")
	page, err = client.Search(context.Background(), r)
	if err != nil || page.State != "zero-matches" {
		t.Fatal("successful empty RSS did not establish availability")
	}
	status, body = 404, "<?xml version=\"1.0\" encoding=\"UTF-8\">\n<error>Fulltext search unavailable</error>\n<detail>The fulltext search engine is not available for this content.</detail>\n"
	page, err = client.Search(context.Background(), r)
	if err != nil || page.State != "unavailable" {
		t.Fatal("pinned index absence was not recognized")
	}
	body = `<error>Missing entry</error>`
	if _, err = client.Search(context.Background(), r); err == nil {
		t.Fatal("unrelated 404 became index absence")
	}
	before := calls
	r.Query = " \t "
	page, err = client.Search(context.Background(), r)
	if err != nil || page.State != "blank-query" || calls != before {
		t.Fatal("blank query contacted reader")
	}
	for _, query := range []string{"\xff", strings.Repeat("a", 513)} {
		r.Query = query
		if _, err := client.Search(context.Background(), r); err == nil {
			t.Fatal("invalid query accepted")
		}
	}
	r.Query, r.Offset = "Hamlet", 1<<32-20
	if _, err := client.Search(context.Background(), r); err == nil {
		t.Fatal("offset overflow accepted")
	}
}

func TestSearchAdmissionAndCancellation(t *testing.T) {
	entered, release := make(chan struct{}, 4), make(chan struct{})
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		entered <- struct{}{}
		select {
		case <-release:
		case <-r.Context().Done():
			return
		}
		w.Header().Set("Content-Type", "application/xml")
		fmt.Fprint(w, rss(""))
	}))
	defer backend.Close()
	client := NewClient()
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := client.Search(context.Background(), request(backend.URL)); err != nil {
				t.Error(err)
			}
		}()
	}
	for i := 0; i < 4; i++ {
		select {
		case <-entered:
		case <-time.After(time.Second):
			t.Fatal("four calls were not admitted")
		}
	}
	if _, err := client.Search(context.Background(), request(backend.URL)); err == nil {
		t.Fatal("fifth concurrent call admitted")
	}
	close(release)
	wg.Wait()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := client.Search(ctx, request(backend.URL)); err == nil {
		t.Fatal("cancellation ignored")
	}
}
