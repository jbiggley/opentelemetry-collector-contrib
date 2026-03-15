package discovery

import "context"

// ExporterEndpoint is a parsed endpoint extracted from the discovery config.
type ExporterEndpoint struct {
	Host   string
	Port   int
	Scheme string // maps to the protocol field in NetworkTest
}

// Discoverer returns the current set of endpoints to probe.
// Implementations may read from static config (ConfigDiscoverer) or,
// in a future phase, from a companion netsyntheticsextension via
// component.Host.GetExtensions().
type Discoverer interface {
	Discover(ctx context.Context) ([]ExporterEndpoint, error)
}
