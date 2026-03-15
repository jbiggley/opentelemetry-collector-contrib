package netsyntheticsreceiver // import "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver"

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/consumer"
	"go.opentelemetry.io/collector/receiver"

	internalconfig "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/config"
	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/metadata"
	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/network"
	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/outputs"
	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/types"
)

// NewFactory creates a factory for the netsynthetics receiver.
func NewFactory() receiver.Factory {
	return receiver.NewFactory(
		metadata.Type,
		createDefaultConfig,
		receiver.WithMetrics(createMetricsReceiver, metadata.MetricsStability),
	)
}

func createDefaultConfig() component.Config {
	return &Config{
		CollectionInterval: 60 * time.Second,
		Timeout:            5 * time.Second,
		ExporterDiscovery: ExporterDiscoveryConfig{
			Enabled:           false,
			DiscoveryInterval: 5 * time.Minute,
			AllowedSchemes:    []string{"http", "https", "grpc", "tcp"},
		},
		Limits: LimitsConfig{
			MaxConcurrentProbes: 128,
			MaxHops:             32,
			HopTimeout:          500 * time.Millisecond,
		},
	}
}

func createMetricsReceiver(
	ctx context.Context,
	settings receiver.Settings,
	cfg component.Config,
	next consumer.Metrics,
) (receiver.Metrics, error) {
	rcfg, ok := cfg.(*Config)
	if !ok {
		return nil, fmt.Errorf("invalid config type: %T", cfg)
	}

	probers := map[string]network.Prober{
		"tcp":   network.NewTCPProber(),
		"http":  network.NewHTTPProber(),
		"https": network.NewHTTPProber(),
		"dns":   network.NewDNSProber(),
	}

	var initialTests []*types.NetworkTest
	for _, p := range rcfg.Probes {
		// ParseEndpoint handles default ports for http/https/tcp.
		// Prepend the protocol so the URL parser has a scheme to work with.
		target := p.Target
		if !strings.Contains(target, "://") {
			target = p.Protocol + "://" + target
		}
		host, protocol, port, err := internalconfig.ParseEndpoint(target)
		if err != nil {
			return nil, fmt.Errorf("probe %q: invalid target %q: %w", p.Name, p.Target, err)
		}
		test := &types.NetworkTest{
			Key:      "manual://" + p.Name,
			Host:     host,
			Port:     port,
			Protocol: protocol,
			Timeout:  p.Timeout,
			Interval: p.Interval,
			Enabled:  p.Enabled,
			DNS:      types.DNSConfig{Enabled: p.DNS},
		}
		initialTests = append(initialTests, test)
	}

	probeCfg := &types.Config{Tests: make([]types.NetworkTest, len(initialTests))}
	for i, t := range initialTests {
		probeCfg.Tests[i] = *t
	}
	internalconfig.ApplyDefaults(probeCfg)

	tester := network.NewTester(probers, initialTests, settings.Logger)
	sched := outputs.NewScheduler(next)
	return newController(ctx, settings, rcfg, tester, sched), nil
}
