package supervisor

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestProcessDoesNotDuplicateLiveChild(t *testing.T) {
	if os.Getenv("ZIMWEB_PROCESS_TEST") == "1" {
		time.Sleep(30 * time.Second)
		return
	}
	t.Setenv("ZIMWEB_PROCESS_TEST", "1")
	p := &Process{}
	if err := p.startCommand(os.Args[0], "-test.run=^TestProcessDoesNotDuplicateLiveChild$"); err != nil {
		t.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := p.Stop(ctx); err != nil {
			t.Error(err)
		}
	}()
	if err := p.startCommand(os.Args[0], "-test.run=^TestProcessDoesNotDuplicateLiveChild$"); err == nil {
		t.Fatal("second live reader started")
	}
}
