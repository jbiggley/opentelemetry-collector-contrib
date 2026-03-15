package outputs

import (
	"context"

	"go.opentelemetry.io/collector/consumer"
	pmetric "go.opentelemetry.io/collector/pdata/pmetric"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/metrics"
	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/types"
)

// Scheduler coordinates how often results are collected and pushed into the
// Collector metrics pipeline.
type Scheduler struct {
	builder *metrics.Builder
	sink    consumer.Metrics
}

// NewScheduler creates a new Scheduler that pushes metrics into the provided consumer.
func NewScheduler(sink consumer.Metrics) *Scheduler {
	return &Scheduler{
		builder: metrics.NewBuilder(),
		sink:    sink,
	}
}

// ConsumeResults converts probe results into OTLP metrics and forwards them to the consumer.
func (s *Scheduler) ConsumeResults(ctx context.Context, results []types.TestResult) error {
	if len(results) == 0 {
		return nil
	}
	md := s.builder.BuildMetrics(ctx, results)
	if md.ResourceMetrics().Len() == 0 {
		return nil
	}
	return s.sink.ConsumeMetrics(ctx, md)
}

// Helper to allow easy testing without wiring a full consumer.
func BuildMetricsFromResults(ctx context.Context, results []types.TestResult) pmetric.Metrics {
	return metrics.NewBuilder().BuildMetrics(ctx, results)
}
