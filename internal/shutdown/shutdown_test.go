package shutdown

import (
	"context"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/go-logr/logr"
)

func TestCancelAfterSignal(t *testing.T) {
	const delay = 200 * time.Millisecond
	sigCh := make(chan os.Signal, 1)
	ctx, cancel := cancelAfterSignal(context.Background(), sigCh, delay, logr.Discard())
	defer cancel()

	sigCh <- syscall.SIGTERM
	start := time.Now()
	select {
	case <-ctx.Done():
		t.Fatal("canceled before the delay")
	case <-time.After(delay / 2):
	}

	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("not canceled after the delay")
	}
	if elapsed := time.Since(start); elapsed < delay {
		t.Errorf("canceled after %s, want at least %s", elapsed, delay)
	}
}

func TestCancelAfterSignalParentCanceled(t *testing.T) {
	parent, cancelParent := context.WithCancel(context.Background())
	ctx, cancel := cancelAfterSignal(parent, make(chan os.Signal), time.Hour, logr.Discard())
	defer cancel()

	cancelParent()
	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("not canceled with the parent")
	}
}
