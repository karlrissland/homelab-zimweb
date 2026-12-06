package server

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReaderMethodAndUpstreamFailure(t *testing.T) {
	r := NewReader(readySession(t, "http://127.0.0.1:1"), nil)
	response := httptest.NewRecorder()
	r.ServeHTTP(response, httptest.NewRequest("POST", "/page", nil))
	if response.Code != 405 || response.Header().Get("Allow") != "GET, HEAD" {
		t.Fatal("method contract broken")
	}
	response = httptest.NewRecorder()
	r.ServeHTTP(response, httptest.NewRequest("GET", "/page", nil))
	if response.Code != 502 || strings.Contains(response.Body.String(), "127.0.0.1") {
		t.Fatal("upstream failure leaked private endpoint")
	}
}
