package network

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/types"
)

// TCPProber checks reachability via a raw TCP dial.
// Used for protocol "tcp" and as a fallback for unknown protocols.
type TCPProber struct{}

func NewTCPProber() *TCPProber { return &TCPProber{} }

func (p *TCPProber) Probe(_ context.Context, test *types.NetworkTest) types.TestResult {
	result := types.TestResult{
		Host:      test.Host,
		Port:      test.Port,
		Protocol:  test.Protocol,
		Timestamp: time.Now().Unix(),
	}

	timeout := test.Timeout
	if timeout == 0 {
		timeout = 5 * time.Second
	}

	start := time.Now()
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", test.Host, test.Port), timeout)
	if err != nil {
		result.Reachable = false
		result.Error = err.Error()
		return result
	}
	defer conn.Close()

	result.Reachable = true
	result.Latency = time.Since(start).Nanoseconds()
	result.Address = conn.RemoteAddr().String()
	return result
}
