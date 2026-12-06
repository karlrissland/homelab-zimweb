package integration

import (
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestControllerManagementAndAutomaticRecovery(t *testing.T) {
	if os.Getenv("ZIMWEB_TEST_HELPER") == "" {
		t.Skip("native Linux checks required")
	}
	address := func() string {
		t.Helper()
		listener, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		address := listener.Addr().String()
		if err := listener.Close(); err != nil {
			t.Fatal(err)
		}
		return address
	}
	reader, management := address(), address()
	path := filepath.Join(t.TempDir(), "archive.zim")
	command := exec.Command("/usr/local/bin/zimweb")
	command.Env = append(os.Environ(), "ZIMWEB_ARCHIVE_PATH="+path, "ZIMWEB_LISTEN="+reader,
		"ZIMWEB_MANAGEMENT_LISTEN="+management, "ZIMWEB_PROBE_INTERVAL=100ms", "ZIMWEB_PROBE_TIMEOUT=1s")
	command.Stdout, command.Stderr = os.Stderr, os.Stderr
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	defer func() {
		if err := command.Process.Signal(syscall.SIGTERM); err != nil {
			t.Error(err)
			return
		}
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(20 * time.Second):
			t.Error("controller did not shut down")
			if err := command.Process.Kill(); err != nil {
				t.Error(err)
			}
		}
	}()
	client := &http.Client{Timeout: time.Second}
	wait := func(origin, path string, status int, contains string) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for {
			response, err := client.Get("http://" + origin + path)
			if err == nil {
				bytes, readErr := io.ReadAll(response.Body)
				response.Body.Close()
				if readErr == nil && response.StatusCode == status && strings.Contains(string(bytes), contains) {
					return
				}
			}
			if time.Now().After(deadline) {
				t.Fatalf("%s%s did not reach %d (%s)", origin, path, status, contains)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	wait(management, "/healthz", 200, "ok")
	wait(management, "/status", 200, "missing-archive")
	wait(management, "/readyz", 503, "")
	wait(reader, "/page.html", 503, "")
	fixture, err := os.ReadFile(filepath.Join(os.Getenv("ZIMWEB_TEST_FIXTURES"), "fallback.zim"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, fixture, 0600); err != nil {
		t.Fatal(err)
	}
	wait(management, "/readyz", 200, "")
	wait(reader, "/page.html", 200, "Original text")
	wait(reader, "/healthz", 200, "entry: healthz")
	if err := os.Rename(path, path+".offline"); err != nil {
		t.Fatal(err)
	}
	wait(management, "/readyz", 503, "")
	wait(management, "/healthz", 200, "ok")
	if err := os.Rename(path+".offline", path); err != nil {
		t.Fatal(err)
	}
	wait(management, "/readyz", 200, "")
	wait(reader, "/page.html", 200, "Original text")
	replacement, err := os.ReadFile(filepath.Join(os.Getenv("ZIMWEB_TEST_FIXTURES"), "main.zim"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+".replacement", replacement, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path+".replacement", path); err != nil {
		t.Fatal(err)
	}
	wait(management, "/status", 200, "replacement-required")
	wait(management, "/readyz", 503, "")
	restart := func(archivePath string) {
		t.Helper()
		if err := command.Process.Signal(syscall.SIGTERM); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(20 * time.Second):
			t.Fatal("previous full instance did not stop")
		}
		environment := append(command.Env, "ZIMWEB_ARCHIVE_PATH="+archivePath)
		command = exec.Command("/usr/local/bin/zimweb")
		command.Env, command.Stdout, command.Stderr = environment, os.Stderr, os.Stderr
		if err := command.Start(); err != nil {
			t.Fatal(err)
		}
		done = make(chan error, 1)
		go func() { done <- command.Wait() }()
		wait(management, "/readyz", 200, "")
	}
	restart(path)
	wait(reader, "/", 200, "Original navigation")
	nextPath := filepath.Join(filepath.Dir(path), "new-settings.zim")
	if err := os.WriteFile(nextPath, fixture, 0600); err != nil {
		t.Fatal(err)
	}
	restart(nextPath)
	wait(reader, "/", 200, "Archive entries")
	wait(reader, "/page.html", 200, "Original text")
}
