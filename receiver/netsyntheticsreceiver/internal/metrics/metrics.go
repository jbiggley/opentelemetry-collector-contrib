package metrics

import (
	"context"
	"time"

	"go.opentelemetry.io/collector/pdata/pcommon"
	pmetric "go.opentelemetry.io/collector/pdata/pmetric"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/types"
)

// Builder transforms low-level probe results into OTLP metrics.
type Builder struct{}

// NewBuilder creates a new metrics Builder.
func NewBuilder() *Builder {
	return &Builder{}
}

// BuildMetrics converts a slice of TestResult into a pmetric.Metrics batch.
func (b *Builder) BuildMetrics(_ context.Context, results []types.TestResult) pmetric.Metrics {
	md := pmetric.NewMetrics()
	if len(results) == 0 {
		return md
	}

	rm := md.ResourceMetrics().AppendEmpty()
	sm := rm.ScopeMetrics().AppendEmpty()

	for _, r := range results {
		ts := time.Unix(r.Timestamp, 0)

		// probe_success
		gauge := sm.Metrics().AppendEmpty()
		gauge.SetName("network.synthetics.probe_success")
		gauge.SetUnit("{bool}")
		dp := gauge.SetEmptyGauge().DataPoints().AppendEmpty()
		dp.SetTimestamp(pcommon.NewTimestampFromTime(ts))
		if r.Reachable {
			dp.SetDoubleValue(1)
		} else {
			dp.SetDoubleValue(0)
		}
		setCommonAttrs(dp, r)

		// total_latency
		if r.Latency > 0 {
			gauge = sm.Metrics().AppendEmpty()
			gauge.SetName("network.synthetics.total_latency")
			gauge.SetUnit("ms")
			dp = gauge.SetEmptyGauge().DataPoints().AppendEmpty()
			dp.SetTimestamp(pcommon.NewTimestampFromTime(ts))
			dp.SetDoubleValue(float64(r.Latency) / float64(time.Millisecond))
			setCommonAttrs(dp, r)
		}

		// dns_latency
		if r.DNSLatency > 0 {
			gauge = sm.Metrics().AppendEmpty()
			gauge.SetName("network.synthetics.dns_latency")
			gauge.SetUnit("ms")
			dp = gauge.SetEmptyGauge().DataPoints().AppendEmpty()
			dp.SetTimestamp(pcommon.NewTimestampFromTime(ts))
			dp.SetDoubleValue(float64(r.DNSLatency) / float64(time.Millisecond))
			setCommonAttrs(dp, r)
		}

		// http_status_code
		if r.StatusCode != 0 {
			gauge = sm.Metrics().AppendEmpty()
			gauge.SetName("network.synthetics.http_status_code")
			gauge.SetUnit("{status}")
			dp = gauge.SetEmptyGauge().DataPoints().AppendEmpty()
			dp.SetTimestamp(pcommon.NewTimestampFromTime(ts))
			dp.SetDoubleValue(float64(r.StatusCode))
			setCommonAttrs(dp, r)
		}
	}

	return md
}

func setCommonAttrs(dp pmetric.NumberDataPoint, r types.TestResult) {
	attrs := dp.Attributes()
	attrs.PutStr("target", r.Host)
	if r.Port != 0 {
		attrs.PutInt("port", int64(r.Port))
	}
	if r.Protocol != "" {
		attrs.PutStr("protocol", r.Protocol)
	}
	if r.IPVersion != 0 {
		attrs.PutInt("ip_version", int64(r.IPVersion))
	}
}
