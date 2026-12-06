package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestListingDuringSourceReplacement(t *testing.T) {
	if os.Getenv("ZIMWEB_TEST_HELPER") == "" {
		t.Skip("native Linux checks required")
	}
	fixtures := os.Getenv("ZIMWEB_TEST_FIXTURES")
	first, err := os.ReadFile(filepath.Join(fixtures, "legacy-filtered.zim"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(filepath.Join(fixtures, "fallback.zim"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "changing.zim")
	if err := os.WriteFile(path, first, 0600); err != nil {
		t.Fatal(err)
	}
	probe, err := native(t, map[string]any{"version": 1, "operation": "probe", "path": path})
	if err != nil {
		t.Fatal(err)
	}
	stop, done := make(chan struct{}), make(chan error, 1)
	go func() {
		for n := 0; ; n++ {
			select {
			case <-stop:
				done <- nil
				return
			default:
			}
			bytes := first
			if n%2 == 0 {
				bytes = second
			}
			pending := path + ".pending"
			if err := os.WriteFile(pending, bytes, 0600); err != nil {
				done <- err
				return
			}
			if err := os.Rename(pending, path); err != nil {
				done <- err
				return
			}
			time.Sleep(time.Millisecond)
		}
	}()
	defer func() {
		close(stop)
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	for i := 0; i < 20; i++ {
		result, err := native(t, map[string]any{"version": 1, "operation": "list", "path": path, "expected": probe["fingerprint"], "start": probe["begin"]})
		if err != nil {
			if result["error"] != "source-changed" && result["error"] != "replacement-required" {
				t.Fatalf("uncategorized replacement: %+v", result)
			}
			continue
		}
		if result["fingerprint"].(map[string]any)["uuid"] != probe["fingerprint"].(map[string]any)["uuid"] {
			t.Fatal("another archive's listing accepted")
		}
		for _, value := range result["rows"].([]any) {
			path := value.(map[string]any)["path"].(string)
			if path != "-/style.css" && path != "A/page.html" && path != "I/image.svg" && path != "J/script.js" {
				t.Fatal("mixed archive rows accepted")
			}
		}
	}
}

func TestNativeListing(t *testing.T) {
	for _, fixture := range []string{"fallback", "empty", "legacy", "legacy-filtered", "unreadable-main"} {
		t.Run(fixture, func(t *testing.T) {
			path := filepath.Join(os.Getenv("ZIMWEB_TEST_FIXTURES"), fixture+".zim")
			probe, err := native(t, map[string]any{"version": 1, "operation": "probe", "path": path})
			if err != nil {
				t.Fatal(err)
			}
			start := probe["begin"].(float64)
			result, err := native(t, map[string]any{"version": 1, "operation": "list", "path": path, "expected": probe["fingerprint"], "start": start})
			if err != nil {
				t.Fatalf("list failed: %v: %+v", err, result)
			}
			rows, ok := result["rows"].([]any)
			if !ok || len(rows) > 50 || result["next"].(float64)-start > 200 {
				t.Fatalf("unbounded or missing rows: %+v", result)
			}
			if fixture == "empty" && (len(rows) != 0 || result["hasMore"] != false) {
				t.Fatal("empty content misreported")
			}
			if fixture == "legacy" {
				if len(rows) != 4 {
					t.Fatalf("legacy namespace filtering: %d", len(rows))
				}
				for _, value := range rows {
					row := value.(map[string]any)
					if row["path"] == "M/Title" {
						t.Fatal("metadata was exposed")
					}
				}
			}
			if fixture == "fallback" && (len(rows) != 50 || result["hasMore"] != true) {
				t.Fatal("pagination did not bound first page")
			}
			all := append([]any(nil), rows...)
			for result["hasMore"] == true {
				start = result["next"].(float64)
				result, err = native(t, map[string]any{"version": 1, "operation": "list", "path": path, "expected": probe["fingerprint"], "start": start})
				if err != nil {
					t.Fatal(err)
				}
				page := result["rows"].([]any)
				if len(page) > 50 || result["next"].(float64)-start > 200 {
					t.Fatal("later page exceeded bounds")
				}
				all = append(all, page...)
			}
			if fixture == "fallback" || fixture == "unreadable-main" {
				errors, absentTitle, home := 0, false, false
				for _, value := range all {
					row := value.(map[string]any)
					if row["error"] == "redirect-limit" {
						errors++
					}
					if row["title"] == "" || (strings.HasPrefix(row["path"].(string), "pages/") && row["title"] == row["path"]) {
						absentTitle = true
					}
					if row["path"] == "Home" && row["mime"] == "text/html" && row["error"] == nil {
						home = true
					}
				}
				if errors != 2 || !absentTitle || !home {
					t.Fatalf("row errors/title absence/metadata-only access changed: errors=%d absentTitle=%t home=%t", errors, absentTitle, home)
				}
			}
			bad, err := native(t, map[string]any{"version": 1, "operation": "list", "path": path, "expected": probe["fingerprint"], "start": uint64(1) << 32})
			if err == nil || bad["error"] == nil {
				t.Fatal("raw index overflow accepted")
			}
			probe["fingerprint"].(map[string]any)["uuid"] = "00000000000000000000000000000000"
			bad, err = native(t, map[string]any{"version": 1, "operation": "list", "path": path, "expected": probe["fingerprint"], "start": probe["begin"]})
			if err == nil || bad["error"] != "replacement-required" {
				t.Fatal("listing accepted another archive identity")
			}
		})
	}
}
