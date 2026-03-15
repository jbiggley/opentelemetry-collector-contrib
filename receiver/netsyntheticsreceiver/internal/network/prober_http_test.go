package network

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/types"
)

func testHTTPProbe(t *testing.T, handler http.Handler) (types.TestResult, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	addr := srv.Listener.Addr().(*net.TCPAddr)
	result := NewHTTPProber().Probe(context.Background(), &types.NetworkTest{
		Host:     addr.IP.String(),
		Port:     addr.Port,
		Protocol: "http",
		Timeout:  2 * time.Second,
	})
	return result, srv
}

func TestHTTPProber_200(t *testing.T) {
	result, srv := testHTTPProbe(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	assert.True(t, result.Reachable)
	assert.Equal(t, 200, result.StatusCode)
	assert.Greater(t, result.Latency, int64(0))
	assert.Empty(t, result.Error)
}

func TestHTTPProber_404(t *testing.T) {
	result, srv := testHTTPProbe(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	// Any HTTP response means the endpoint is reachable
	assert.True(t, result.Reachable)
	assert.Equal(t, 404, result.StatusCode)
	assert.Empty(t, result.Error)
}

func TestHTTPProber_ConnectionRefused(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()

	result := NewHTTPProber().Probe(context.Background(), &types.NetworkTest{
		Host:     "127.0.0.1",
		Port:     port,
		Protocol: "http",
		Timeout:  500 * time.Millisecond,
	})

	assert.False(t, result.Reachable)
	assert.NotEmpty(t, result.Error)
	assert.Equal(t, 0, result.StatusCode)
}
