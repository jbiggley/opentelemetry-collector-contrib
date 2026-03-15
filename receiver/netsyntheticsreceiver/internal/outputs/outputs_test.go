package outputs

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/consumer/consumertest"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/types"
)

func TestConsumeResults_Empty(t *testing.T) {
	sink := consumertest.NewNop()
	s := NewScheduler(sink)
	err := s.ConsumeResults(context.Background(), nil)
	require.NoError(t, err)
}

func TestConsumeResults_NonEmpty(t *testing.T) {
	sink := &consumertest.MetricsSink{}
	s := NewScheduler(sink)
	results := []types.TestResult{
		{Host: "h", Protocol: "tcp", Reachable: true, Timestamp: time.Now().Unix(), Latency: 1},
	}
	err := s.ConsumeResults(context.Background(), results)
	require.NoError(t, err)
	assert.Equal(t, 1, len(sink.AllMetrics()))
}

func TestConsumeResults_ConsumerError(t *testing.T) {
	s := NewScheduler(consumertest.NewErr(errors.New("downstream error")))
	results := []types.TestResult{
		{Host: "h", Protocol: "tcp", Reachable: true, Timestamp: time.Now().Unix(), Latency: 1},
	}
	err := s.ConsumeResults(context.Background(), results)
	require.Error(t, err)
}

func TestConsumeResults_NonEmptyAlwaysProducesNonEmptyResourceMetrics(t *testing.T) {
	// Confirms the md.ResourceMetrics().Len()==0 guard never masks errors
	// when results are present.
	sink := &consumertest.MetricsSink{}
	s := NewScheduler(sink)
	results := []types.TestResult{
		{Host: "h", Protocol: "tcp", Reachable: false, Timestamp: time.Now().Unix()},
	}
	_ = s.ConsumeResults(context.Background(), results)
	assert.Equal(t, 1, len(sink.AllMetrics()), "consumer must be called for non-empty results")
}
