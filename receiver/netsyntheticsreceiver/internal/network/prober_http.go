package network

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/types"
)

// HTTPProber issues an HTTP GET and captures the response status code.
// Reachable is true for any HTTP response, regardless of status code.
// Wall-clock latency covers DNS + TCP + TLS + full request/response cycle
// and maps to the total_latency metric.
// Used for protocols "http" and "https".
type HTTPProber struct{}

func NewHTTPProber() *HTTPProber { return &HTTPProber{} }

func (p *HTTPProber) Probe(ctx context.Context, test *types.NetworkTest) types.TestResult {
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

	client := &http.Client{Timeout: timeout}
	url := fmt.Sprintf("%s://%s:%d", test.Protocol, test.Host, test.Port)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		result.Reachable = false
		result.Error = err.Error()
		return result
	}

	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		result.Reachable = false
		result.Error = err.Error()
		return result
	}
	defer resp.Body.Close()

	result.Reachable = true
	result.Latency = time.Since(start).Nanoseconds()
	result.StatusCode = resp.StatusCode
	return result
}
