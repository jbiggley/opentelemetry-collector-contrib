package metrics

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/pdata/pmetric"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/types"
)

func TestBuildMetrics_AllFields(t *testing.T) {
	b := NewBuilder()
	results := []types.TestResult{
		{
			Host:       "host1",
			Port:       443,
			Protocol:   "https",
			Reachable:  true,
			Timestamp:  time.Now().Unix(),
			Latency:    1_000_000,
			DNSLatency: 500_000,
			StatusCode: 200,
			IPVersion:  4,
		},
	}

	md := b.BuildMetrics(context.Background(), results)
	require.Equal(t, 1, md.ResourceMetrics().Len())

	sm := md.ResourceMetrics().At(0).ScopeMetrics().At(0)
	names := make(map[string]pmetric.Metric)
	for i := 0; i < sm.Metrics().Len(); i++ {
		m := sm.Metrics().At(i)
		names[m.Name()] = m
	}

	assert.Contains(t, names, "network.synthetics.probe_success")
	assert.Contains(t, names, "network.synthetics.total_latency")
	assert.Contains(t, names, "network.synthetics.dns_latency")
	assert.Contains(t, names, "network.synthetics.http_status_code")

	dp := names["network.synthetics.probe_success"].Gauge().DataPoints().At(0)
	assert.Equal(t, float64(1), dp.DoubleValue())
	assert.Equal(t, "host1", dp.Attributes().AsRaw()["target"])
	assert.Equal(t, int64(443), dp.Attributes().AsRaw()["port"])
}

func TestBuildMetrics_ZeroLatencyOmitted(t *testing.T) {
	b := NewBuilder()
	results := []types.TestResult{
		{Host: "h", Protocol: "tcp", Reachable: true, Timestamp: time.Now().Unix(),
			Latency: 0, DNSLatency: 0, StatusCode: 0},
	}

	md := b.BuildMetrics(context.Background(), results)
	sm := md.ResourceMetrics().At(0).ScopeMetrics().At(0)
	for i := 0; i < sm.Metrics().Len(); i++ {
		name := sm.Metrics().At(i).Name()
		assert.NotEqual(t, "network.synthetics.total_latency", name)
		assert.NotEqual(t, "network.synthetics.dns_latency", name)
		assert.NotEqual(t, "network.synthetics.http_status_code", name)
	}
}

func TestBuildMetrics_MultipleResults(t *testing.T) {
	b := NewBuilder()
	results := []types.TestResult{
		{Host: "a", Protocol: "tcp", Reachable: true, Timestamp: time.Now().Unix(), Latency: 1},
		{Host: "b", Protocol: "tcp", Reachable: false, Timestamp: time.Now().Unix(), Latency: 2},
	}

	md := b.BuildMetrics(context.Background(), results)
	sm := md.ResourceMetrics().At(0).ScopeMetrics().At(0)

	successMetrics := 0
	for i := 0; i < sm.Metrics().Len(); i++ {
		if sm.Metrics().At(i).Name() == "network.synthetics.probe_success" {
			successMetrics += sm.Metrics().At(i).Gauge().DataPoints().Len()
		}
	}
	assert.Equal(t, 2, successMetrics)
}

func TestBuildMetrics_EmptyResults(t *testing.T) {
	md := NewBuilder().BuildMetrics(context.Background(), nil)
	assert.Equal(t, 0, md.ResourceMetrics().Len())
}
