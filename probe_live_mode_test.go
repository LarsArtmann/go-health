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

// Live mode ([WithRefreshInterval] zero) is a mode, not a freeze. Start still
// runs one initial batch and publishes it, so the guard that serves the
// background cache must not answer live-mode readiness from that snapshot:
// after Start a live probe would otherwise report the boot-time batch forever
// and never run another check — the opposite of what the mode promises.
//
// The fixtures below flip a check's result between requests, which is the only
// way to tell "evaluated now" from "served the Start snapshot".

// flippableProbe builds a live-mode probe whose single check reports fail once
// broken is set. batches counts evaluations so a test can also pin how often
// the batch actually ran.
func flippableProbe(t *testing.T, opts ...health.Option) (*health.Probe, *atomic.Bool, *atomic.Int64) {
	t.Helper()

	var broken atomic.Bool

	var batches atomic.Int64

	base := []health.Option{
		health.WithRefreshInterval(0),
		health.WithCriticalServices("svc"),
	}
	opts = append(base, opts...)

	probe := health.NewWithHealthCheck(func(context.Context) map[string]error {
		batches.Add(1)

		if broken.Load() {
			return map[string]error{"svc": errors.New("down")}
		}

		return map[string]error{"svc": nil}
	}, opts...)

	return probe, &broken, &batches
}

// TestLiveMode_ReadinessEvaluatesAfterStart is the regression pin for the
// frozen-live-mode bug: the initial Start batch must not become the answer to
// every later readiness request.
func TestLiveMode_ReadinessEvaluatesAfterStart(t *testing.T) {
	t.Parallel()

	probe, broken, _ := flippableProbe(t)

	mustStart(t, probe, t.Context())

	handler := probe.ReadinessHandler()

	if rec := doRequest(t, handler, "/readyz"); rec.Code != http.StatusOK {
		t.Fatalf("healthy readiness: want 200, got %d", rec.Code)
	}

	broken.Store(true)

	rec := doRequest(t, handler, "/readyz")
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf(
			"after the check started failing, live-mode readiness answered %d; want 503 — the Start snapshot is frozen (want live evaluation)",
			rec.Code,
		)
	}
}

// TestLiveMode_EveryRequestRunsABatch pins WithLiveThrottle's documented
// contract: without a throttle, live mode runs one batch per request.
func TestLiveMode_EveryRequestRunsABatch(t *testing.T) {
	t.Parallel()

	probe, _, batches := flippableProbe(t)

	mustStart(t, probe, t.Context())

	before := batches.Load()

	handler := probe.ReadinessHandler()

	const requests = 3

	for range requests {
		doRequest(t, handler, "/readyz")
	}

	if ran := batches.Load() - before; ran != requests {
		t.Errorf("%d live-mode readiness requests ran %d batches, want %d", requests, ran, requests)
	}
}

// TestLiveMode_CachedResponseTracksTheLastEvaluation pins the read side: a
// served live evaluation is an observation, so programmatic readers
// (CachedResponse, Status, a dashboard) see it instead of a zero-value pass.
// Before the fix a live probe answered "pass, no checks" no matter what the
// checks reported.
func TestLiveMode_CachedResponseTracksTheLastEvaluation(t *testing.T) {
	t.Parallel()

	probe, broken, _ := flippableProbe(t)

	mustStart(t, probe, t.Context())

	broken.Store(true)

	doRequest(t, probe.ReadinessHandler(), "/readyz")

	cached := probe.CachedResponse()

	check, ok := cached.Checks["svc"]
	if !ok {
		t.Fatalf("CachedResponse has no %q check after a live evaluation: %v", "svc", cached.Checks)
	}

	if check.Status != health.StatusFail {
		t.Errorf("cached svc status = %q, want fail (the last live evaluation)", check.Status)
	}

	if cached.Status != health.StatusFail {
		t.Errorf("cached roll-up = %q, want fail", cached.Status)
	}
}

// TestCacheMode_StillServesWithoutEvaluating is the guard on the other side of
// the fix: with a background cache, readiness must keep answering from the
// published snapshot (no batch per request).
func TestCacheMode_StillServesWithoutEvaluating(t *testing.T) {
	t.Parallel()

	probe, _, batches := flippableProbe(t, health.WithRefreshInterval(time.Hour))

	mustStart(t, probe, t.Context())

	before := batches.Load()

	handler := probe.ReadinessHandler()

	for range 3 {
		doRequest(t, handler, "/readyz")
	}

	if ran := batches.Load() - before; ran != 0 {
		t.Errorf("cached-mode readiness ran %d batches, want 0 (served from the snapshot)", ran)
	}
}
