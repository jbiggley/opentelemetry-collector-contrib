package netsyntheticsreceiver // import "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver"

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/confmap/confmaptest"
)

func TestConfigUnmarshal(t *testing.T) {
	cm, err := confmaptest.LoadConf("testdata/config.yaml")
	require.NoError(t, err)
	sub, err := cm.Sub("receivers::netsynthetics")
	require.NoError(t, err)

	cfg := &Config{}
	require.NoError(t, sub.Unmarshal(cfg))
	require.NoError(t, cfg.Validate())

	require.Equal(t, 30*time.Second, cfg.CollectionInterval)
	require.Equal(t, 5*time.Second, cfg.Timeout)
	require.Len(t, cfg.Probes, 2)
}

func TestConfigInvalid(t *testing.T) {
	cm, err := confmaptest.LoadConf("testdata/config_invalid.yaml")
	require.NoError(t, err)
	sub, err := cm.Sub("receivers::netsynthetics")
	require.NoError(t, err)

	cfg := &Config{}
	require.NoError(t, sub.Unmarshal(cfg))
	require.Error(t, cfg.Validate())
}

