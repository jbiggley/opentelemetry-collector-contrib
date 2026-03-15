package network

import (
	"context"
	"net"
	"time"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/types"
)

// DNSProber resolves a hostname and records lookup latency.
// Used for protocol "dns".
type DNSProber struct{}

func NewDNSProber() *DNSProber { return &DNSProber{} }

func (p *DNSProber) Probe(ctx context.Context, test *types.NetworkTest) types.TestResult {
	result := types.TestResult{
		Host:      test.Host,
		Port:      test.Port,
		Protocol:  test.Protocol,
		Timestamp: time.Now().Unix(),
	}

	if test.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, test.Timeout)
		defer cancel()
	}

	start := time.Now()
	addrs, err := net.DefaultResolver.LookupHost(ctx, test.Host)
	if err != nil {
		result.Reachable = false
		result.Error = err.Error()
		return result
	}

	result.Reachable = true
	result.DNSLatency = time.Since(start).Nanoseconds()
	if len(addrs) > 0 {
		result.Address = addrs[0]
	}
	return result
}
