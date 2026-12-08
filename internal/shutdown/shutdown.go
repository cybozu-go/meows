// Package shutdown provides a context that is canceled some time after the process receives a signal.
package shutdown

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-logr/logr"
)

// Delay is the time to keep running after receiving SIGINT or SIGTERM.
// Kubernetes removes a terminating Pod from the Service endpoints asynchronously,
// and clients may still access the Pod during that time.
const Delay = 5 * time.Second

// NotifyContext returns a copy of parent that is canceled Delay after the process receives SIGINT or SIGTERM.
// Calling stop cancels the context and stops relaying the signals.
func NotifyContext(parent context.Context, logger logr.Logger) (ctx context.Context, stop context.CancelFunc) {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	ctx, cancel := cancelAfterSignal(parent, sigCh, Delay, logger)
	return ctx, func() {
		signal.Stop(sigCh)
		cancel()
	}
}

func cancelAfterSignal(parent context.Context, sigCh <-chan os.Signal, delay time.Duration, logger logr.Logger) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(parent)
	go func() {
		select {
		case sig := <-sigCh:
			logger.Info("got signal; stop after delay", "signal", sig.String(), "delay", delay.String())
		case <-ctx.Done():
			return
		}
		select {
		case <-time.After(delay):
		case <-ctx.Done():
		}
		cancel()
	}()
	return ctx, cancel
}
