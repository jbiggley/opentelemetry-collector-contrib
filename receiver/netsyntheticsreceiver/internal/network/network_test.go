package network

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/types"
)

func defaultProbers() map[string]Prober {
	return map[string]Prober{
		"tcp":   NewTCPProber(),
		"http":  NewHTTPProber(),
		"https": NewHTTPProber(),
		"dns":   NewDNSProber(),
	}
}

func httpTest(srv *httptest.Server, key string) *types.NetworkTest {
	addr := srv.Listener.Addr().(*net.TCPAddr)
	return &types.NetworkTest{
		Key:      key,
		Host:     addr.IP.String(),
		Port:     addr.Port,
		Protocol: "http",
		Timeout:  2 * time.Second,
		Interval: 50 * time.Millisecond, // fast for tests
		Enabled:  true,
	}
}

func TestTester_ResultsFlowThroughChannel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	tester := NewTester(defaultProbers(), []*types.NetworkTest{httpTest(srv, "manual://test")}, zaptest.NewLogger(t))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tester.Start(ctx)

	select {
	case result := <-tester.Results():
		assert.True(t, result.Reachable)
		assert.Equal(t, 200, result.StatusCode)
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for probe result")
	}
}

func TestTester_UpdateProbes_Add(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	tester := NewTester(defaultProbers(), nil, zaptest.NewLogger(t))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tester.Start(ctx)

	// Add a probe after Start
	tester.UpdateProbes([]*types.NetworkTest{httpTest(srv, "manual://added")}, nil)

	select {
	case result := <-tester.Results():
		assert.True(t, result.Reachable)
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for result from added probe")
	}
}

func TestTester_UpdateProbes_Remove(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	test := httpTest(srv, "manual://to-remove")
	tester := NewTester(defaultProbers(), []*types.NetworkTest{test}, zaptest.NewLogger(t))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tester.Start(ctx)

	// Drain one result to confirm it's running
	select {
	case <-tester.Results():
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for initial result")
	}

	// Remove the probe
	tester.UpdateProbes(nil, []*types.NetworkTest{test})

	// Drain any in-flight results, then confirm silence
	time.Sleep(500 * time.Millisecond)
	for len(tester.Results()) > 0 {
		<-tester.Results()
	}
	time.Sleep(500 * time.Millisecond)
	assert.Equal(t, 0, len(tester.Results()), "expected no results after probe removed")
}

func TestTester_UpdateProbes_NilSlices(t *testing.T) {
	tester := NewTester(defaultProbers(), nil, zaptest.NewLogger(t))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tester.Start(ctx)

	// Must not panic
	assert.NotPanics(t, func() {
		tester.UpdateProbes(nil, nil)
		tester.UpdateProbes([]*types.NetworkTest{}, []*types.NetworkTest{})
	})
}

func TestTester_UnknownProtocol_NocrashErrorResult(t *testing.T) {
	tester := NewTester(defaultProbers(), []*types.NetworkTest{
		{
			Key:      "manual://bogus",
			Host:     "localhost",
			Port:     80,
			Protocol: "bogus",
			Timeout:  1 * time.Second,
			Interval: 50 * time.Millisecond,
			Enabled:  true,
		},
	}, zaptest.NewLogger(t))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tester.Start(ctx)

	select {
	case result := <-tester.Results():
		assert.False(t, result.Reachable)
		assert.Contains(t, result.Error, "unsupported protocol")
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for error result")
	}
}

// Ensure require is used to satisfy import (used implicitly via assert helpers).
var _ = require.New
