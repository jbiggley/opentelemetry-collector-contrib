package netsyntheticsreceiver // import "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver"

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/confmap/confmaptest"
	"go.opentelemetry.io/collector/consumer/consumertest"
	"go.opentelemetry.io/collector/receiver/receivertest"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/metadata"
)

func TestNewFactoryType(t *testing.T) {
	f := NewFactory()
	require.Equal(t, metadata.Type, f.Type())
}

func TestCreateMetricsReceiver(t *testing.T) {
	f := NewFactory()
	cfg := f.CreateDefaultConfig()

	set := receivertest.NewNopSettings(metadata.Type)
	sink := consumertest.NewNop()

	_, err := f.CreateMetrics(context.Background(), set, cfg, sink)
	require.NoError(t, err)
}

func TestCreateMetricsReceiverFromConfigFile(t *testing.T) {
	f := NewFactory()

	cm, err := confmaptest.LoadConf("testdata/config.yaml")
	require.NoError(t, err)
	sub, err := cm.Sub("receivers::netsynthetics")
	require.NoError(t, err)

	cfg := &Config{}
	require.NoError(t, sub.Unmarshal(cfg))
	require.NoError(t, cfg.Validate())

	set := receivertest.NewNopSettings(metadata.Type)
	sink := consumertest.NewNop()

	_, err = f.CreateMetrics(context.Background(), set, cfg, sink)
	require.NoError(t, err)
}
