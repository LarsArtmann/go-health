package health_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/larsartmann/go-health"
)

// ExampleNewChecks_keepHandRolledContract pins docs/replacing-your-health.md:
// a hand-rolled "/health" endpoint keeps its path and its 200/503 contract
// while the named-check probe grades underneath it. The cache is not
// critical, so its failure is "warn" and stays 200; the database is, so its
// failure is 503.
func ExampleNewChecks_keepHandRolledContract() {
	var (
		cacheDown  bool
		databaseUp = true
	)

	probe := health.NewChecks(map[string]health.CheckFunc{
		"database": func(context.Context) error {
			if databaseUp {
				return nil
			}

			return errors.New("connection refused")
		},
		"cache": func(context.Context) error {
			if cacheDown {
				return errors.New("connection refused")
			}

			return nil
		},
	},
		health.WithCriticalServices("database"),
		health.WithRefreshInterval(0),
		health.WithLiveThrottle(time.Nanosecond),
	)

	if err := probe.Start(context.Background()); err != nil {
		fmt.Println("start:", err)

		return
	}
	defer probe.Shutdown()

	mux := http.NewServeMux()
	probe.RegisterRoutes(mux, health.Routes{
		Liveness:  "GET /healthz",
		Readiness: "GET /health",
		Startup:   "GET /startupz",
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	cacheDown = true
	fmt.Println("cache down:", get(probe, server.URL+"/health"))

	cacheDown = false
	databaseUp = false
	fmt.Println("database down:", get(probe, server.URL+"/health"))

	// Output:
	// cache down: 200 warn
	// database down: 503 fail
}

// get fetches url and returns "status-code roll-up". With a nanosecond
// throttle every request evaluates live and stores its result, so the
// snapshot after the request is the body the request was served.
func get(probe *health.Probe, url string) string {
	resp, err := http.Get(url) //nolint:noctx // example
	if err != nil {
		return err.Error()
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	return fmt.Sprintf("%d %s", resp.StatusCode, probe.CachedResponse().Status)
}
