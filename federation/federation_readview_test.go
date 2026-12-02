package federation_test

import (
	"encoding/json/v2"
	"net/http"
	"sync/atomic"
	"testing"

	health "github.com/larsartmann/go-health"
	federation "github.com/larsartmann/go-health/federation"
)

// countingUpstream serves a fixed document and counts how many requests it
// received, so a test can pin the HTTP cost of a read instead of trusting a
// comment. Every read path is one fetch per remote; the point of
// [federation.Prober.ReadView] is that ONE call stays at one fetch per remote
// even though it returns two views.
func countingUpstream(tb testing.TB, doc health.Response) (jsonRemote, *atomic.Int64) {
	tb.Helper()

	payload, err := json.Marshal(doc, json.Deterministic(true))
	if err != nil {
		tb.Fatalf("marshal test document: %v", err)
	}

	var hits atomic.Int64

	remote := newRemote(tb, func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(payload)
	})

	return remote, &hits
}

// TestReadView_OneFetchPerRemote pins the reason ReadView exists: the merged
// response and the per-remote roll-up come from ONE fetch pass. Reading both
// through CachedResponse + SourceStatuses costs two passes per remote; on the
// deployed ten-remote hub that duplicate pass doubled every rendered tick's
// loopback traffic.
func TestReadView_OneFetchPerRemote(t *testing.T) {
	t.Parallel()

	degraded, degradedHits := countingUpstream(t, health.Response{
		Status: health.StatusWarn,
		Checks: map[string]health.Check{"queue": {Status: health.StatusWarn}},
	})
	healthy, healthyHits := countingUpstream(t, health.Response{
		Status: health.StatusPass,
		Checks: map[string]health.Check{"db": {Status: health.StatusPass}},
	})

	prober := mustNew(t, []federation.Remote{
		{Name: "degraded", URL: degraded.server.URL},
		{Name: "healthy", URL: healthy.server.URL},
	})

	merged, statuses := prober.ReadView()

	if got := degradedHits.Load(); got != 1 {
		t.Errorf("degraded remote fetched %d times for one ReadView, want exactly 1", got)
	}

	if got := healthyHits.Load(); got != 1 {
		t.Errorf("healthy remote fetched %d times for one ReadView, want exactly 1", got)
	}

	if merged.Status != health.StatusWarn {
		t.Errorf("merged status = %q, want warn (worst of the remotes)", merged.Status)
	}

	for _, key := range []string{"degraded/queue", "healthy/db"} {
		if _, ok := merged.Checks[key]; !ok {
			t.Errorf("merged checks missing namespaced key %q: %v", key, merged.Checks)
		}
	}

	want := map[string]health.Status{
		"degraded": health.StatusWarn,
		"healthy":  health.StatusPass,
	}

	if len(statuses) != len(want) {
		t.Fatalf("statuses = %v, want one entry per remote (%d)", statuses, len(want))
	}

	for name, expected := range want {
		if got, ok := statuses[name]; !ok || got != expected {
			t.Errorf("%s = %q (present=%v), want %q", name, got, ok, expected)
		}
	}
}

// TestReadView_MatchesTheTwoAccessors pins equivalence: ReadView is a
// fetch-count optimization, not a different read. Its outputs must agree with
// CachedResponse and SourceStatuses for the same fixture, including the dark
// remote and the draining-remote verdict.
func TestReadView_MatchesTheTwoAccessors(t *testing.T) {
	t.Parallel()

	healthy := serveDocument(t, health.Response{Status: health.StatusPass})
	draining := serveDocument(t, health.Response{Status: health.StatusPass, ShuttingDown: true})

	remotes := []federation.Remote{
		{Name: "healthy", URL: healthy.server.URL},
		{Name: "draining", URL: draining.server.URL},
		{Name: "dark", URL: darkUpstream()},
	}

	viaReadView, readViewStatuses := mustNew(t, remotes).ReadView()
	viaAccessors, accessorStatuses := mustNew(
		t,
		remotes,
	).CachedResponse(),
		mustNew(
			t,
			remotes,
		).SourceStatuses()

	if viaReadView.Status != viaAccessors.Status {
		t.Errorf(
			"ReadView status = %q, accessors status = %q",
			viaReadView.Status,
			viaAccessors.Status,
		)
	}

	if len(viaReadView.Checks) != len(viaAccessors.Checks) {
		t.Errorf("ReadView checks = %d, accessors checks = %d",
			len(viaReadView.Checks), len(viaAccessors.Checks))
	}

	for name, expected := range accessorStatuses {
		if got, ok := readViewStatuses[name]; !ok || got != expected {
			t.Errorf("%s = %q (present=%v) via ReadView, want %q via SourceStatuses",
				name, got, ok, expected)
		}
	}

	if _, ok := viaReadView.Checks["dark/reachable"]; !ok {
		t.Error("ReadView must keep the dark remote's synthetic reachable row")
	}
}

// TestReadView_HubDrainOverlaysResponseOnly pins the drain boundary on the
// new path: ReadView's response carries the hub's own drain (readiness flips),
// while the per-remote verdicts stay the remotes' own health.
func TestReadView_HubDrainOverlaysResponseOnly(t *testing.T) {
	t.Parallel()

	healthy := serveDocument(t, health.Response{Status: health.StatusPass})

	prober := mustNew(t, []federation.Remote{{Name: "healthy", URL: healthy.server.URL}})

	prober.MarkShuttingDown()

	merged, statuses := prober.ReadView()

	if !merged.ShuttingDown || merged.Status != health.StatusFail {
		t.Errorf("drained hub: shutting_down=%v status=%q, want true/fail",
			merged.ShuttingDown, merged.Status)
	}

	if got := statuses["healthy"]; got != health.StatusPass {
		t.Errorf("healthy = %q after the hub drained, want pass", got)
	}
}

// TestReadView_AdvancesStartupLatch pins that ReadView is a full read: unlike
// the verdict-only accessor it merges, so a successful fetch latches its
// remote exactly as CachedResponse does.
func TestReadView_AdvancesStartupLatch(t *testing.T) {
	t.Parallel()

	healthy := serveDocument(t, health.Response{Status: health.StatusPass})

	prober := mustNew(t, []federation.Remote{{Name: "healthy", URL: healthy.server.URL}})

	if prober.StartupComplete() {
		t.Fatal("startup latch set before any read")
	}

	prober.ReadView()

	if !prober.StartupComplete() {
		t.Error("ReadView did not advance the startup latch; it is a full read")
	}
}
