package federation_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	health "github.com/larsartmann/go-health"
	federation "github.com/larsartmann/go-health/federation"
	"github.com/samber/do/v2"
)

var _ do.HealthcheckerWithContext = (*federation.Prober)(nil)

// TestHealthCheck_FollowsMergedVerdict pins the do-cascade contract: a
// federation is only unhealthy when its merged roll-up is fail.
func TestHealthCheck_FollowsMergedVerdict(t *testing.T) {
	t.Parallel()

	upstream := healthyUpstream(t)

	tests := []struct {
		name    string
		remotes []federation.Remote
		wantErr bool
	}{
		{
			name:    "healthy remotes pass the cascade",
			remotes: []federation.Remote{{Name: "a", URL: upstream.server.URL}},
		},
		{
			name:    "a dark remote fails the cascade",
			remotes: []federation.Remote{{Name: "a", URL: darkUpstream()}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := mustNew(t, tt.remotes).HealthCheck(t.Context())

			if !tt.wantErr {
				if err != nil {
					t.Fatalf("HealthCheck = %v, want nil", err)
				}

				return
			}

			if !errors.Is(err, health.ErrProbeUnhealthy) {
				t.Fatalf("HealthCheck = %v, want an ErrProbeUnhealthy wrap", err)
			}
		})
	}
}

// TestStartupHandler_LatchedAnswersWithoutFetching pins the fast path: once
// every remote latch is set the startup poll costs zero remote requests.
func TestStartupHandler_LatchedAnswersWithoutFetching(t *testing.T) {
	t.Parallel()

	var requests atomic.Int64

	upstream := newRemote(t, func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)

		_, _ = w.Write([]byte(`{"status":"pass","checks":{}}`))
	})
	fed := mustNew(t, []federation.Remote{{Name: "a", URL: upstream.server.URL}})
	handler := fed.StartupHandler()

	first := httptest.NewRecorder()
	handler.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/startupz", nil))

	if first.Code != http.StatusOK || !fed.StartupComplete() {
		t.Fatalf(
			"first poll: code %d, latched %v; want 200 and a closed latch",
			first.Code,
			fed.StartupComplete(),
		)
	}

	before := requests.Load()

	second := httptest.NewRecorder()
	handler.ServeHTTP(second, httptest.NewRequest(http.MethodGet, "/startupz", nil))

	if second.Code != http.StatusOK {
		t.Fatalf("latched poll: code %d, want 200", second.Code)
	}

	if got := requests.Load() - before; got != 0 {
		t.Fatalf("latched poll fetched %d remote requests, want 0", got)
	}
}

// TestCachedResponse_OversizedBodyIsNamedAsSuch pins the cap's failure
// mode: a body past the cap is reported as too large, not as a decode error.
func TestCachedResponse_OversizedBodyIsNamedAsSuch(t *testing.T) {
	t.Parallel()

	upstream := newRemote(t, func(w http.ResponseWriter, _ *http.Request) {
		padding := strings.Repeat("x", 1<<20)

		_, _ = w.Write([]byte(`{"status":"pass","checks":{"db":{"error":"` + padding + `"}}}`))
	})
	fed := mustNew(t, []federation.Remote{{Name: "big", URL: upstream.server.URL}})

	resp := fed.CachedResponse()

	if resp.Status != health.StatusFail {
		t.Fatalf("status = %q, want fail for an oversized remote", resp.Status)
	}

	row, ok := resp.Checks["big/reachable"]
	if !ok {
		t.Fatalf("no big/reachable row in %+v", resp.Checks)
	}

	if !strings.Contains(row.Error, "exceeds") {
		t.Fatalf("reachable error = %q, want it to name the size cap", row.Error)
	}
}
