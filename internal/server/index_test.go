package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"homelab-zimweb/internal/archive"
)

type failingListing struct{ err error }

func (s failingListing) Do(context.Context, archive.Request) (archive.Response, error) {
	return archive.Response{}, s.err
}

func TestListingProtocolFailureDoesNotInvalidateHealthyEntries(t *testing.T) {
	for _, failureCase := range []struct {
		err    error
		status int
		ready  bool
	}{
		{&archive.OperationError{Code: "output-limit"}, 502, true},
		{errors.New("malformed helper response"), 502, true},
		{archive.ErrBusy, 503, true},
		{&archive.OperationError{Code: "source-unavailable"}, 503, false},
	} {
		session := readySession(t, "http://127.0.0.1:1")
		session.MainFailed()
		w := httptest.NewRecorder()
		NewReader(session, failingListing{failureCase.err}).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
		if w.Code != failureCase.status || (session.Snapshot().State == "ready") != failureCase.ready {
			t.Fatalf("listing error=%v status=%d state=%s", failureCase.err, w.Code, session.Snapshot().State)
		}
	}
}

type listingStub struct{ response archive.Response }

func (s listingStub) Do(context.Context, archive.Request) (archive.Response, error) {
	return s.response, nil
}

func TestFallbackAndMain(t *testing.T) {
	session := readySession(t, "http://127.0.0.1:1")
	snapshot := session.Snapshot()
	response := archive.Response{Version: 1, Fingerprint: *snapshot.Fingerprint,
		Main: archive.Main{Status: "missing"}, Begin: 0, End: 60, Next: 50, HasMore: true,
		Rows: []archive.Row{{Path: "page.html", Title: "<script>bad</script>", MIME: "text/html"},
			{Path: "book.epub", MIME: "application/epub+zip"}}}
	session.Observe(response)
	recorder := httptest.NewRecorder()
	NewReader(session, listingStub{response}).ServeHTTP(recorder, httptest.NewRequest("GET", "/", nil))
	if recorder.Code != 200 || strings.Contains(recorder.Body.String(), "<script>bad</script>") ||
		!strings.Contains(recorder.Body.String(), "Download") || !strings.Contains(recorder.Body.String(), "?cursor=") {
		t.Fatalf("fallback failed: %d %s", recorder.Code, recorder.Body.String())
	}

	response.Main = archive.Main{Status: "usable", Path: "Home"}
	session.Observe(response)
	recorder = httptest.NewRecorder()
	NewReader(session, nil).ServeHTTP(recorder, httptest.NewRequest("GET", "/?q=preserved", nil))
	if recorder.Code != http.StatusFound || recorder.Header().Get("Location") != "/Home?q=preserved" {
		t.Fatal("main entry/query did not retain archive routing")
	}
}

func TestMainFailureSurvivesPeriodicProbe(t *testing.T) {
	session := readySession(t, "http://127.0.0.1:1")
	r := archive.Response{Version: 1, Fingerprint: *session.Snapshot().Fingerprint,
		Main: archive.Main{Status: "usable", Path: "Home"}}
	session.Observe(r)
	session.MainFailed()
	session.Observe(r)
	if session.Snapshot().Main.Status != "unreadable" {
		t.Fatal("metadata verification forgot the failed main payload")
	}
	session.ReaderStarted()
	session.Observe(r)
	if session.Snapshot().Main.Status != "usable" {
		t.Fatal("fresh reader did not reevaluate main navigation")
	}
}
