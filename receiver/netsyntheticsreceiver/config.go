package netsyntheticsreceiver // import "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver"

import (
	"fmt"
	"time"

	"go.opentelemetry.io/collector/config/confignet"
)

// ExporterDiscoveryConfig controls how exporter-derived targets are discovered.
type ExporterDiscoveryConfig struct {
	Enabled           bool          `mapstructure:"enabled"`
	DiscoveryInterval time.Duration `mapstructure:"discovery_interval"`
	Endpoints         []string      `mapstructure:"endpoints"`
	Exporters         []string      `mapstructure:"exporters"`
	Pipelines         []string      `mapstructure:"pipelines"`
	AllowedSchemes    []string      `mapstructure:"allowed_schemes"`
	IncludeLocalhost  bool          `mapstructure:"include_localhost"`
}

// ProbeConfig describes a single synthetic probe.
type ProbeConfig struct {
	Name     string        `mapstructure:"name"`
	Target   string        `mapstructure:"target"`
	Protocol string        `mapstructure:"protocol"`
	Enabled  bool          `mapstructure:"enabled"`
	Interval time.Duration `mapstructure:"interval"`
	Timeout  time.Duration `mapstructure:"timeout"`

	// DNS controls whether DNS resolution and dns_latency metrics are recorded.
	DNS bool `mapstructure:"dns"`
}

// LimitsConfig controls global limits for the probing engine.
type LimitsConfig struct {
	MaxConcurrentProbes int           `mapstructure:"max_concurrent_probes"`
	MaxHops             int           `mapstructure:"max_hops"`
	HopTimeout          time.Duration `mapstructure:"hop_timeout"`
}

// Config is the top-level configuration for the netsynthetics receiver.
type Config struct {
	CollectionInterval time.Duration           `mapstructure:"collection_interval"`
	Timeout            time.Duration           `mapstructure:"timeout"`
	ExporterDiscovery  ExporterDiscoveryConfig `mapstructure:"exporter_discovery"`
	Probes             []ProbeConfig           `mapstructure:"probes"`
	Limits             LimitsConfig            `mapstructure:"limits"`

	// DerivedTargets allows endpoints from exporters to be turned into probes.
	DerivedTargets []*confignet.TCPAddrConfig `mapstructure:"-"`

	// prevent unkeyed literal initialization
	_ struct{}
}

// Validate performs basic validation of the configuration.
func (c *Config) Validate() error {
	for i, p := range c.Probes {
		if p.Target == "" {
			return fmt.Errorf("probe %d: target is required", i)
		}
		if p.Protocol == "" {
			return fmt.Errorf("probe %d: protocol is required", i)
		}
	}
	return nil
}
