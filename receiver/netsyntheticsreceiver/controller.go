package netsyntheticsreceiver // import "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver"

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/receiver"
	"go.uber.org/zap"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/discovery"
	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/network"
	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/outputs"
	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/types"
)

type controller struct {
	cfg        *Config
	host       component.Host       // stored for future Option B (netsyntheticsextension)
	tester     *network.Tester
	sched      *outputs.Scheduler
	settings   receiver.Settings
	discoverer discovery.Discoverer // nil when discovery disabled
	cancel     context.CancelFunc
	wg         sync.WaitGroup
}

func newController(
	_ context.Context,
	settings receiver.Settings,
	cfg *Config,
	tester *network.Tester,
	sched *outputs.Scheduler,
) *controller {
	return &controller{
		cfg:      cfg,
		tester:   tester,
		sched:    sched,
		settings: settings,
	}
}

func (c *controller) Start(ctx context.Context, host component.Host) error {
	c.host = host // unused this phase; extension point for Option B

	if c.cfg.ExporterDiscovery.Enabled {
		c.discoverer = discovery.NewConfigDiscoverer(
			c.cfg.ExporterDiscovery.Endpoints,
			c.cfg.ExporterDiscovery.AllowedSchemes,
			c.cfg.ExporterDiscovery.IncludeLocalhost,
			c.settings.Logger,
		)
	}

	runCtx, cancel := context.WithCancel(ctx)
	c.cancel = cancel

	c.tester.Start(runCtx)

	c.wg.Add(1)
	go c.probeLoop(runCtx)

	if c.discoverer != nil {
		c.wg.Add(1)
		go c.discoveryLoop(runCtx)
	}

	return nil
}

func (c *controller) Shutdown(_ context.Context) error {
	if c.cancel != nil {
		c.cancel()
	}
	c.tester.Stop()
	c.wg.Wait()
	return nil
}

func (c *controller) probeLoop(ctx context.Context) {
	defer c.wg.Done()

	results := c.tester.Results()
	var batch []types.TestResult
	ticker := time.NewTicker(c.cfg.CollectionInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			if len(batch) > 0 {
				_ = c.sched.ConsumeResults(context.Background(), batch)
			}
			return
		case r := <-results:
			batch = append(batch, r)
		case <-ticker.C:
			if len(batch) > 0 {
				if err := c.sched.ConsumeResults(ctx, batch); err != nil {
					c.settings.Logger.Error("failed to consume results", zap.Error(err))
				}
				batch = batch[:0]
			}
		}
	}
}

func (c *controller) discoveryLoop(ctx context.Context) {
	defer c.wg.Done()

	interval := c.cfg.ExporterDiscovery.DiscoveryInterval
	if interval == 0 {
		interval = 5 * time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	currentKeys := make(map[string]*types.NetworkTest)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			endpoints, err := c.discoverer.Discover(ctx)
			if err != nil {
				c.settings.Logger.Error("endpoint discovery failed, retaining current probe set",
					zap.Error(err))
				continue
			}

			newKeys := make(map[string]*types.NetworkTest, len(endpoints))
			for _, ep := range endpoints {
				key := fmt.Sprintf("discovered://%s://%s:%d", ep.Scheme, ep.Host, ep.Port)
				newKeys[key] = &types.NetworkTest{
					Key:      key,
					Host:     ep.Host,
					Port:     ep.Port,
					Protocol: ep.Scheme,
					Timeout:  c.cfg.Timeout,
					Interval: c.cfg.CollectionInterval,
					Enabled:  true,
				}
			}

			var added, removed []*types.NetworkTest
			for key, test := range newKeys {
				if _, exists := currentKeys[key]; !exists {
					added = append(added, test)
				}
			}
			for key, test := range currentKeys {
				if _, exists := newKeys[key]; !exists {
					removed = append(removed, test)
				}
			}

			if len(added) > 0 || len(removed) > 0 {
				c.tester.UpdateProbes(added, removed)
				currentKeys = newKeys
			}
		}
	}
}
