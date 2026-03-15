package network

import (
	"context"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/types"
)

// Prober executes a single synthetic probe and returns the result.
// Each implementation handles one protocol family.
type Prober interface {
	Probe(ctx context.Context, test *types.NetworkTest) types.TestResult
}
