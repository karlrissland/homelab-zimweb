package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func native(t *testing.T, request map[string]any) (map[string]any, error) {
	t.Helper()
	binary := os.Getenv("ZIMWEB_TEST_HELPER")
	if binary == "" {
		t.Skip("native checks require the Linux integration image")
	}
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary)
	cmd.Stdin = bytes.NewReader(body)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	var result map[string]any
	if parseErr := json.Unmarshal(stdout.Bytes(), &result); parseErr != nil {
		t.Fatalf("invalid native response: %v (%s; %s)", parseErr, stdout.String(), stderr.String())
	}
	return result, err
}

func TestNativeProbe(t *testing.T) {
	dir := os.Getenv("ZIMWEB_TEST_FIXTURES")
	for _, tc := range []struct{ name, main string }{
		{"main", "usable"}, {"fallback", "missing"}, {"non-html", "non-html"},
		{"looping-main", "redirect-limit"}, {"unreadable-main", "unreadable"},
		{"empty", "missing"}, {"legacy", "usable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := native(t, map[string]any{"version": 1, "operation": "probe", "path": filepath.Join(dir, tc.name+".zim")})
			if err != nil || result["error"] != nil {
				t.Fatalf("probe failed: %v: %+v", err, result)
			}
			main, ok := result["main"].(map[string]any)
			if !ok || main["status"] != tc.main {
				t.Fatalf("main status: %+v, want %s", main, tc.main)
			}
			fp, ok := result["fingerprint"].(map[string]any)
			if !ok || fp["uuid"] == "" || fp["length"].(float64) <= 80 {
				t.Fatalf("invalid fingerprint: %+v", fp)
			}
		})
	}
	for _, path := range []string{filepath.Join(dir, "missing.zim"), dir} {
		result, err := native(t, map[string]any{"version": 1, "operation": "probe", "path": path})
		if err == nil || result["error"] == nil {
			t.Fatalf("invalid source accepted: %+v", result)
		}
	}
}
