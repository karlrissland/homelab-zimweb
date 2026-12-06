package server

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"homelab-zimweb/internal/archive"
	"homelab-zimweb/internal/supervisor"
)

func TestManagementLivenessReadinessAndSanitization(t *testing.T) {
	session, err := supervisor.NewSession(100 * time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewManagement(session)
	check := func(path string, status int) string {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != status {
			t.Fatalf("%s: %d", path, w.Code)
		}
		return w.Body.String()
	}
	check("/healthz", 200)
	check("/readyz", 503)
	session.Observe(archive.Response{Fingerprint: archive.Fingerprint{UUID: "00000000000000000000000000000001", Length: 100}, Main: archive.Main{Status: "missing"}})
	session.Ready("/content/private", "http://127.0.0.1:9999")
	check("/readyz", 200)
	var status map[string]any
	if err := json.Unmarshal([]byte(check("/status", 200)), &status); err != nil {
		t.Fatal(err)
	}
	for key := range status {
		if key != "state" && key != "failureCode" && key != "lastProbeTime" {
			t.Fatalf("private field exposed: %s", key)
		}
	}
	time.Sleep(150 * time.Millisecond)
	check("/readyz", 503)
	check("/healthz", 200)
	if strings.Contains(check("/status", 200), "private") {
		t.Fatal("private endpoint leaked")
	}
	session.Stopping()
	check("/readyz", 503)
	check("/healthz", 200)
}
