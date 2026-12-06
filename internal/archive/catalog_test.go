package archive

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCatalogIdentityAndPrefix(t *testing.T) {
	fp := Fingerprint{UUID: "00000000000000000000000000000001", Length: 100}
	for _, tc := range []struct {
		id, href string
		valid    bool
	}{
		{"urn:uuid:00000000-0000-0000-0000-000000000001", "/content/name%20with%20spaces", true},
		{"urn:uuid:00000000-0000-0000-0000-000000000002", "/content/name", false},
		{"urn:uuid:00000000-0000-0000-0000-000000000001", "https://example.invalid/content/name", false},
	} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `<feed><entry><id>%s</id><link type="text/html" href="%s"/></entry></feed>`, tc.id, tc.href)
		}))
		_, err := Discover(context.Background(), s.URL, fp, time.Second)
		s.Close()
		if (err == nil) != tc.valid {
			t.Fatalf("catalog validation: %v", err)
		}
	}
}
