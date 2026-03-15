package discovery

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"
)

func TestConfigDiscoverer_ValidEndpoints(t *testing.T) {
	d := NewConfigDiscoverer(
		[]string{"http://backend.example.com:4318", "https://ingest.example.com:443"},
		[]string{"http", "https"},
		true, // includeLocalhost
		zaptest.NewLogger(t),
	)

	endpoints, err := d.Discover(context.Background())
	require.NoError(t, err)
	require.Len(t, endpoints, 2)

	assert.Equal(t, "http", endpoints[0].Scheme)
	assert.Equal(t, "backend.example.com", endpoints[0].Host)
	assert.Equal(t, 4318, endpoints[0].Port)

	assert.Equal(t, "https", endpoints[1].Scheme)
	assert.Equal(t, "ingest.example.com", endpoints[1].Host)
	assert.Equal(t, 443, endpoints[1].Port)
}

func TestConfigDiscoverer_UnparseableEndpointSkipped(t *testing.T) {
	d := NewConfigDiscoverer(
		[]string{"://bad-url", "http://good.example.com:80"},
		[]string{"http"},
		true,
		zaptest.NewLogger(t),
	)

	endpoints, err := d.Discover(context.Background())
	require.NoError(t, err)
	require.Len(t, endpoints, 1)
	assert.Equal(t, "good.example.com", endpoints[0].Host)
}

func TestConfigDiscoverer_IncludeLocalhostFalse_FiltersLoopback(t *testing.T) {
	d := NewConfigDiscoverer(
		[]string{
			"http://127.0.0.1:4317",
			"http://127.0.0.2:4317",
			"http://[::1]:4317",
			"http://external.example.com:4317",
		},
		[]string{"http"},
		false, // includeLocalhost = false
		zaptest.NewLogger(t),
	)

	endpoints, err := d.Discover(context.Background())
	require.NoError(t, err)
	require.Len(t, endpoints, 1)
	assert.Equal(t, "external.example.com", endpoints[0].Host)
}

func TestConfigDiscoverer_AllowedSchemesFilters(t *testing.T) {
	d := NewConfigDiscoverer(
		[]string{"grpc://collector.example.com:4317", "http://collector.example.com:4318"},
		[]string{"http"}, // grpc not allowed
		true,
		zaptest.NewLogger(t),
	)

	endpoints, err := d.Discover(context.Background())
	require.NoError(t, err)
	require.Len(t, endpoints, 1)
	assert.Equal(t, "http", endpoints[0].Scheme)
}

func TestConfigDiscoverer_EmptyEndpoints(t *testing.T) {
	d := NewConfigDiscoverer(nil, []string{"http"}, true, zaptest.NewLogger(t))

	endpoints, err := d.Discover(context.Background())
	require.NoError(t, err)
	assert.Empty(t, endpoints)
}
