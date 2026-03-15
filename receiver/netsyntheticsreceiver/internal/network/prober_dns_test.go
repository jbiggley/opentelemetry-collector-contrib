package network

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/types"
)

func TestDNSProber_Success(t *testing.T) {
	result := NewDNSProber().Probe(context.Background(), &types.NetworkTest{
		Host:     "localhost",
		Protocol: "dns",
		Timeout:  2 * time.Second,
	})

	assert.True(t, result.Reachable)
	assert.NotEmpty(t, result.Address)
	assert.Greater(t, result.DNSLatency, int64(0))
	assert.Empty(t, result.Error)
}

func TestDNSProber_InvalidHost(t *testing.T) {
	result := NewDNSProber().Probe(context.Background(), &types.NetworkTest{
		Host:     "invalid.invalid",
		Protocol: "dns",
		Timeout:  2 * time.Second,
	})

	assert.False(t, result.Reachable)
	assert.NotEmpty(t, result.Error)
}
