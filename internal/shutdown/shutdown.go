// Package shutdown provides a context that is canceled some time after the process receives a signal.
package shutdown

import (
	"context"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/go-logr/logr"
)

// DefaultDelay is the time to keep running after receiving SIGINT or SIGTERM.
// Kubernetes removes a terminating Pod from the Service endpoints asynchronously,
// and clients may still access the Pod during that time.
const DefaultDelay = 5 * time.Second

// DelayEnv is the environment variable to change the delay in seconds.
// It is compatible with cybozu-go/well.
const DelayEnv = "CANCELLATION_DELAY_SECONDS"

// NotifyContext returns a copy of parent that is canceled some time after the process receives SIGINT or SIGTERM.
// The time is DefaultDelay, or the value of DelayEnv if it is set.
// Calling stop cancels the context and stops relaying the signals.
func NotifyContext(parent context.Context, logger logr.Logger) (ctx context.Context, stop context.CancelFunc) {
	delay := delayFromEnv(logger)
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	ctx, cancel := cancelAfterSignal(parent, sigCh, delay, logger)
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

// delayFromEnv returns the delay specified by DelayEnv.
// It returns DefaultDelay if DelayEnv is not set or invalid, and 0 if it is negative.
func delayFromEnv(logger logr.Logger) time.Duration {
	v := os.Getenv(DelayEnv)
	if v == "" {
		return DefaultDelay
	}
	sec, err := strconv.Atoi(v)
	if err != nil {
		logger.Error(err, "invalid delay; use the default", "env", DelayEnv, "value", v, "delay", DefaultDelay.String())
		return DefaultDelay
	}
	if sec < 0 {
		logger.Info("negative delay; use 0", "env", DelayEnv, "value", v)
		return 0
	}
	return time.Duration(sec) * time.Second
}
