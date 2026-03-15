package discovery

import (
	"context"
	"net"

	"go.uber.org/zap"

	internalconfig "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/config"
)

// ConfigDiscoverer resolves endpoints from a static list in the receiver config.
// It re-evaluates the list on each Discover call, so config hot-reload is
// reflected on the next discovery_interval tick without a receiver restart.
type ConfigDiscoverer struct {
	endpoints        []string
	allowedSchemes   map[string]bool
	includeLocalhost bool
	log              *zap.Logger
}

// NewConfigDiscoverer constructs a ConfigDiscoverer.
// Pass the fields from ExporterDiscoveryConfig directly to avoid an import
// cycle between the root package and internal/discovery.
func NewConfigDiscoverer(endpoints []string, allowedSchemes []string, includeLocalhost bool, log *zap.Logger) *ConfigDiscoverer {
	allowed := make(map[string]bool, len(allowedSchemes))
	for _, s := range allowedSchemes {
		allowed[s] = true
	}
	return &ConfigDiscoverer{
		endpoints:        endpoints,
		allowedSchemes:   allowed,
		includeLocalhost: includeLocalhost,
		log:              log,
	}
}

// Discover parses the configured endpoint strings, applies scheme and
// loopback filters, and returns the resulting set.
func (d *ConfigDiscoverer) Discover(_ context.Context) ([]ExporterEndpoint, error) {
	var out []ExporterEndpoint
	for _, raw := range d.endpoints {
		host, scheme, port, err := internalconfig.ParseEndpoint(raw)
		if err != nil {
			d.log.Warn("skipping unparseable discovery endpoint", zap.String("endpoint", raw), zap.Error(err))
			continue
		}
		if len(d.allowedSchemes) > 0 && !d.allowedSchemes[scheme] {
			continue
		}
		if !d.includeLocalhost && isLoopback(host) {
			continue
		}
		out = append(out, ExporterEndpoint{Host: host, Port: port, Scheme: scheme})
	}
	return out, nil
}

func isLoopback(host string) bool {
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	return ip.IsLoopback()
}
