package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/types"
)

func TestApplyDefaults_ZeroInterval(t *testing.T) {
	cfg := &types.Config{Tests: []types.NetworkTest{{Host: "h", Protocol: "tcp"}}}
	ApplyDefaults(cfg)
	assert.Equal(t, 30*time.Second, cfg.Tests[0].Interval)
}

func TestApplyDefaults_ZeroTimeout(t *testing.T) {
	cfg := &types.Config{Tests: []types.NetworkTest{{Host: "h", Protocol: "tcp"}}}
	ApplyDefaults(cfg)
	assert.Equal(t, 5*time.Second, cfg.Tests[0].Timeout)
}

func TestParseEndpoint_BareHostname(t *testing.T) {
	host, scheme, port, err := ParseEndpoint("myhost")
	require.NoError(t, err)
	assert.Equal(t, "myhost", host)
	assert.Equal(t, "http", scheme)
	assert.Equal(t, 80, port)
}

func TestParseEndpoint_FullURLCustomPort(t *testing.T) {
	host, scheme, port, err := ParseEndpoint("https://collector.example.com:4318")
	require.NoError(t, err)
	assert.Equal(t, "collector.example.com", host)
	assert.Equal(t, "https", scheme)
	assert.Equal(t, 4318, port)
}

func TestParseEndpoint_HTTPSDefaultPort(t *testing.T) {
	host, scheme, port, err := ParseEndpoint("https://secure.example.com")
	require.NoError(t, err)
	assert.Equal(t, "secure.example.com", host)
	assert.Equal(t, "https", scheme)
	assert.Equal(t, 443, port)
}

func TestParseEndpoint_GRPCNoPort_DefaultsTo80(t *testing.T) {
	_, scheme, port, err := ParseEndpoint("grpc://collector.example.com")
	require.NoError(t, err)
	assert.Equal(t, "grpc", scheme)
	assert.Equal(t, 80, port) // intentional fallback; grpc has no reserved default in ParseEndpoint
}

func TestParseEndpoint_EmptyString(t *testing.T) {
	_, _, _, err := ParseEndpoint("")
	require.Error(t, err)
}
