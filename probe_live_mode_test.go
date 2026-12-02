package health_test

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	health "github.com/larsartmann/go-health"
)

// Live mode ([WithRefreshInterval] zero) disables the background loop; it does
// not make readiness re-run the batch. Start still runs one initial batch and
// publishes it, and readiness serves that snapshot until something publishes a
// newer one. The only publisher outside the refresh loop is a throttled live
// evaluation ([WithLiveThrottle]); without it a started live-mode probe
// answers readiness from the boot-time batch for the rest of its life.
//
// These tests pin that contract from the outside. The fixtures flip a check's
// result between requests, which is the only way to tell "evaluated now" from
// "served the Start snapshot".

// errServiceDown is the check failure behind flippableProbe's broken state.
var errServiceDown = errors.New("down")

// flippableProbe builds a live-mode probe whose single check reports fail once
// broken is set. batches counts evaluations so a test can also pin how often
// the batch actually ran.
func flippableProbe(
	t *testing.T,
	opts ...health.Option,
) (*health.Probe, *atomic.Bool, *atomic.Int64) {
	t.Helper()

	var broken atomic.Bool

	var batches atomic.Int64

	opts = append([]health.Option{
		health.WithRefreshInterval(0),
		health.WithCriticalServices("svc"),
	}, opts...)

	probe := health.NewWithHealthCheck(func(context.Context) map[string]error {
		batches.Add(1)

		if broken.Load() {
			return map[string]error{"svc": errServiceDown}
		}

		return map[string]error{"svc": nil}
	}, opts...)

	return probe, &broken, &batches
}

// TestLiveMode_StartedProbeServesTheStartSnapshot pins the read path without
// a throttle: readiness runs zero batches and keeps answering the boot-time
// result even after the underlying check went bad.
func TestLiveMode_StartedProbeServesTheStartSnapshot(t *testing.T) {
	t.Parallel()

	probe, broken, batches := flippableProbe(t)

	mustStart(t, probe, t.Context())
	t.Cleanup(probe.Shutdown)

	before := batches.Load()
	handler := probe.ReadinessHandler()

	for range 3 {
		if rec := doRequest(t, handler, "/readyz"); rec.Code != http.StatusOK {
			t.Fatalf("healthy readiness: want 200, got %d", rec.Code)
		}
	}

	if ran := batches.Load() - before; ran != 0 {
		t.Errorf("3 unthrottled live-mode readiness requests ran %d batches, want 0", ran)
	}

	broken.Store(true)

	if rec := doRequest(t, handler, "/readyz"); rec.Code != http.StatusOK {
		t.Errorf(
			"without WithLiveThrottle readiness answered %d; want 200 (the published Start snapshot)",
			rec.Code,
		)
	}
}

// TestLiveMode_NeverStartedProbeEvaluatesPerRequest pins the other half: with
// no published snapshot there is nothing to serve, so every request runs one
// live batch.
func TestLiveMode_NeverStartedProbeEvaluatesPerRequest(t *testing.T) {
	t.Parallel()

	probe, broken, batches := flippableProbe(t)
	t.Cleanup(probe.Shutdown)

	handler := probe.ReadinessHandler()

	if rec := doRequest(t, handler, "/readyz"); rec.Code != http.StatusOK {
		t.Fatalf("healthy readiness: want 200, got %d", rec.Code)
	}

	broken.Store(true)

	if rec := doRequest(t, handler, "/readyz"); rec.Code != http.StatusServiceUnavailable {
		t.Errorf(
			"after the check started failing, unstarted live-mode readiness answered %d; want 503",
			rec.Code,
		)
	}

	if ran := batches.Load(); ran != 2 {
		t.Errorf("2 live-mode readiness requests ran %d batches, want 2", ran)
	}
}

// TestLiveMode_ThrottleIsWhatRefreshesTheSnapshot pins the documented pairing:
// with WithLiveThrottle set, a snapshot older than the window is replaced by a
// live evaluation, and the served result follows the dependency again.
func TestLiveMode_ThrottleIsWhatRefreshesTheSnapshot(t *testing.T) {
	t.Parallel()

	probe, broken, batches := flippableProbe(t, health.WithLiveThrottle(time.Millisecond))

	mustStart(t, probe, t.Context())
	t.Cleanup(probe.Shutdown)

	handler := probe.ReadinessHandler()

	if rec := doRequest(t, handler, "/readyz"); rec.Code != http.StatusOK {
		t.Fatalf("healthy readiness: want 200, got %d", rec.Code)
	}

	time.Sleep(5 * time.Millisecond)
	broken.Store(true)

	before := batches.Load()

	if rec := doRequest(t, handler, "/readyz"); rec.Code != http.StatusServiceUnavailable {
		t.Errorf(
			"after the check started failing, throttled live-mode readiness answered %d; want 503",
			rec.Code,
		)
	}

	if ran := batches.Load() - before; ran != 1 {
		t.Errorf("a stale snapshot under WithLiveThrottle ran %d batches, want 1", ran)
	}

	cached := probe.CachedResponse()

	check, ok := cached.Checks["svc"]
	if !ok {
		t.Fatalf(
			"CachedResponse has no %q check after a throttled evaluation: %v",
			"svc",
			cached.Checks,
		)
	}

	if check.Status != health.StatusFail {
		t.Errorf(
			"cached svc status = %q, want fail (the throttled evaluation is published)",
			check.Status,
		)
	}
}
