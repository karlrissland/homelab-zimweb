package archive

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestHelperSerializesAndPrioritizes(t *testing.T) {
	h := NewHelper("unused", "/archive.zim", time.Second)
	defer h.Close()
	started, release := make(chan string, 10), make(chan struct{})
	var active atomic.Int32
	h.execute = func(ctx context.Context, r Request) (Response, error) {
		if active.Add(1) != 1 {
			t.Error("more than one helper")
		}
		defer active.Add(-1)
		started <- r.Operation
		<-release
		return Response{Version: 1}, nil
	}
	first := make(chan error, 1)
	go func() { _, err := h.Do(context.Background(), Request{Operation: "list"}); first <- err }()
	<-started
	waiting := make(chan error, 1)
	go func() { _, err := h.Do(context.Background(), Request{Operation: "list"}); waiting <- err }()
	probe := make(chan error, 1)
	go func() { _, err := h.Do(context.Background(), Request{Operation: "probe"}); probe <- err }()
	deadline := time.Now().Add(time.Second)
	for {
		h.mu.Lock()
		queued := len(h.queue) == 1 && h.probe != nil
		h.mu.Unlock()
		if queued {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("requests were not queued")
		}
		time.Sleep(time.Millisecond)
	}
	release <- struct{}{}
	if <-started != "probe" {
		t.Fatal("source probe lost priority")
	}
	release <- struct{}{}
	if <-started != "list" {
		t.Fatal("queued list lost")
	}
	release <- struct{}{}
	for _, result := range []chan error{first, waiting, probe} {
		if err := <-result; err != nil {
			t.Fatal(err)
		}
	}
}

func TestHelperTracksStalledWork(t *testing.T) {
	h := NewHelper("unused", "/archive.zim", 20*time.Millisecond)
	defer h.Close()
	started, release := make(chan struct{}), make(chan struct{})
	h.execute = func(ctx context.Context, r Request) (Response, error) {
		close(started)
		<-release
		return Response{}, ctx.Err()
	}
	done := make(chan error, 1)
	go func() { _, err := h.Do(context.Background(), Request{Operation: "probe"}); done <- err }()
	<-started
	if err := <-done; !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("deadline not surfaced: %v", err)
	}
	if _, err := h.Do(context.Background(), Request{Operation: "list"}); !errors.Is(err, ErrBusy) {
		t.Fatalf("work admitted behind stuck process: %v", err)
	}
	close(release)
}
