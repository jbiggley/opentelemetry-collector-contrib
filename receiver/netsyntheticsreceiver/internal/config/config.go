package config

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/types"
)

// FromYAMLConfig loads a probing config from a YAML document.
func FromYAMLConfig(data []byte) (*types.Config, error) {
	var cfg types.Config
	if err := yamlUnmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	applyDefaults(&cfg)

	if err := validateConfig(&cfg); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return &cfg, nil
}

var yamlUnmarshal = func(data []byte, out interface{}) error {
	return yamlImpl.Unmarshal(data, out)
}

type yamlAPI interface {
	Unmarshal([]byte, interface{}) error
}

var yamlImpl yamlAPI

func init() {
	yamlImpl = yamlV3{}
}

type yamlV3 struct{}

func (yamlV3) Unmarshal(data []byte, out interface{}) error {
	return yamlUnmarshalV3(data, out)
}

var yamlUnmarshalV3 = func(data []byte, out interface{}) error {
	return fmt.Errorf("yaml v3 unmarshal not wired")
}

func validateConfig(cfg *types.Config) error {
	var errors []string

	if len(cfg.Tests) == 0 {
		errors = append(errors, "no network tests configured")
	}

	for i, test := range cfg.Tests {
		if test.Host == "" {
			errors = append(errors, fmt.Sprintf("test %d: host is required", i))
		}
		if test.Protocol == "" {
			errors = append(errors, fmt.Sprintf("test %d: protocol is required", i))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("configuration validation failed:\n%s", strings.Join(errors, "\n"))
	}

	return nil
}

// ApplyDefaults sets default values on the given config.
func ApplyDefaults(cfg *types.Config) {
	applyDefaults(cfg)
}

func applyDefaults(cfg *types.Config) {
	for i := range cfg.Tests {
		if cfg.Tests[i].Interval == 0 {
			cfg.Tests[i].Interval = 30 * time.Second
		}
		if cfg.Tests[i].Timeout == 0 {
			cfg.Tests[i].Timeout = 5 * time.Second
		}
		if !cfg.Tests[i].DNS.Enabled {
			cfg.Tests[i].DNS.Enabled = true
		}
		if cfg.Tests[i].TLS.MinVersion == "" {
			cfg.Tests[i].TLS.MinVersion = "TLS1.2"
		}
	}
}

// ParseEndpoint splits an endpoint string into host, protocol, and port.
// It is a small refactor of the original parseURL helper.
func ParseEndpoint(endpoint string) (host string, protocol string, portNum int, err error) {
	if endpoint == "" {
		return "", "", 0, fmt.Errorf("empty endpoint")
	}

	if !strings.Contains(endpoint, "://") {
		endpoint = "http://" + endpoint
	}

	u, err := url.Parse(endpoint)
	if err != nil {
		return "", "", 0, fmt.Errorf("parse endpoint: %w", err)
	}

	host = u.Hostname()
	protocol = u.Scheme
	portNum = 80

	if u.Port() != "" {
		portNum, err = strconv.Atoi(u.Port())
		if err != nil {
			return "", "", 0, fmt.Errorf("parse port: %w", err)
		}
	} else if protocol == "https" {
		portNum = 443
	}

	return host, protocol, portNum, nil
}

