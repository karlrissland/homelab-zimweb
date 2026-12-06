package server

import "testing"

func TestRedirectTranslation(t *testing.T) {
	for _, tc := range []struct {
		source, want string
		valid        bool
	}{
		{"/content/selected/a%20b?q=x%2Fy#section", "/a%20b?q=x%2Fy#section", true},
		{"http://127.0.0.1:1234/content/selected/a%2Fb", "/a%2Fb", true},
		{"https://example.org/page", "https://example.org/page", true},
		{"/catalog/v2/entries", "", false},
		{"http://127.0.0.1:1234/search", "", false},
		{"/content/another/page", "", false},
	} {
		result, err := redirect("http://127.0.0.1:1234", "/content/selected", tc.source)
		if (err == nil) != tc.valid || result != tc.want {
			t.Fatalf("redirect %s: %s %v", tc.source, result, err)
		}
	}
}
