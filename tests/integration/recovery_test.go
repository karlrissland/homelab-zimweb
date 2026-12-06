package integration

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"homelab-zimweb/internal/archive"
	"homelab-zimweb/internal/config"
	"homelab-zimweb/internal/supervisor"
)

func TestNativeRecoveryAndFreshBootstrap(t *testing.T) {
	if os.Getenv("ZIMWEB_TEST_HELPER") == "" {
		t.Skip("native Linux checks required")
	}
	original, err := os.ReadFile(filepath.Join(os.Getenv("ZIMWEB_TEST_FIXTURES"), "fallback.zim"))
	if err != nil {
		t.Fatal(err)
	}
	replacement, err := os.ReadFile(filepath.Join(os.Getenv("ZIMWEB_TEST_FIXTURES"), "main.zim"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "archive.zim")
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	c := config.Config{ArchivePath: path, KiwixBinary: "/usr/local/bin/kiwix-serve", ProbeTimeout: time.Second, Threads: 4}
	helper := archive.NewHelper(os.Getenv("ZIMWEB_TEST_HELPER"), path, time.Second)
	defer helper.Close()
	session, err := supervisor.NewSession(time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	reader := supervisor.NewProcess(c, helper, session)
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := reader.Stop(ctx); err != nil {
			t.Error(err)
		}
	}()
	controller := supervisor.NewRecovery(c, reader, session)
	if err := controller.Attempt(context.Background()); err != nil {
		t.Fatal(err)
	}
	before := session.Snapshot()
	if _, err := reader.Search(context.Background(), "original", 0); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, path+".offline"); err != nil {
		t.Fatal(err)
	}
	if controller.Attempt(context.Background()) == nil || session.Snapshot().State == "ready" || reader.Alive() {
		t.Fatal("source loss was hidden by reader cache")
	}
	if err := os.Rename(path+".offline", path); err != nil {
		t.Fatal(err)
	}
	if err := controller.Attempt(context.Background()); err != nil {
		t.Fatal(err)
	}
	after := session.Snapshot()
	if after.State != "ready" || before.Generation != after.Generation || after.ReaderGeneration != before.ReaderGeneration+1 || after.SearchCapability != "unknown" {
		t.Fatal("recovery lost instance or retained search capability")
	}
	if err := os.WriteFile(path, replacement, 0600); err != nil {
		t.Fatal(err)
	}
	if controller.Attempt(context.Background()) == nil || session.Snapshot().State != "replacement-required" || reader.Alive() {
		t.Fatal("replacement was not latched")
	}
	if controller.Attempt(context.Background()) == nil || reader.Alive() {
		t.Fatal("latched archive reopened")
	}
	fresh, err := supervisor.NewSession(time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	next := supervisor.NewProcess(c, helper, fresh)
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := next.Stop(ctx); err != nil {
			t.Error(err)
		}
	}()
	if err := supervisor.NewRecovery(c, next, fresh).Attempt(context.Background()); err != nil {
		t.Fatal(err)
	}
	if fresh.Snapshot().Generation == before.Generation || fresh.Snapshot().Fingerprint.Same(*before.Fingerprint) || fresh.Snapshot().State != "ready" {
		t.Fatal("fresh startup retained prior fingerprint")
	}
}
