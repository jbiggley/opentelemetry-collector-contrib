package types

import (
	"fmt"
	"time"

	"gopkg.in/yaml.v3"
)

// NetworkTest describes a single network probe definition.
type NetworkTest struct {
	Key      string        `yaml:"-"`          // "manual://name" or "discovered://scheme://host:port"
	Host     string        `yaml:"host"`
	Port     int           `yaml:"port"`
	Protocol string        `yaml:"protocol"`
	Timeout  time.Duration `yaml:"timeout,omitempty"`
	Interval time.Duration `yaml:"interval"`
	Enabled  bool          `yaml:"enabled"`
	DNS      DNSConfig     `yaml:"dns"`
	TLS      TLSConfig     `yaml:"tls"`
}

type DNSConfig struct {
	Enabled     bool   `yaml:"enabled"`
	RecordTypes string `yaml:"recordtypes"`
	ResolvePTR  bool   `yaml:"resolveptr"`
}

type TLSConfig struct {
	Verify          bool          `yaml:"verify"`
	VerifyChain     bool          `yaml:"verifychain"`
	MinVersion      string        `yaml:"minversion"`
	CertExpiryAlert time.Duration `yaml:"certexpiryalert"`
}

// TestResult represents the outcome of running a NetworkTest.
type TestResult struct {
	Host         string `json:"host"`
	Port         int    `json:"port"`
	Protocol     string `json:"protocol"`
	Reachable    bool   `json:"reachable"`
	Timestamp    int64  `json:"timestamp"`
	DNSLatency   int64  `json:"dnsLatency,omitempty"`
	Latency      int64  `json:"latency,omitempty"`
	Address      string `json:"address,omitempty"`
	Error        string `json:"error,omitempty"`
	IPVersion    int    `json:"ipVersion,omitempty"`
	ResponseData string `json:"responseData,omitempty"`
	StatusCode   int    `json:"statusCode,omitempty"`
}

// LoggingConfig contains logging-related configuration for the probing engine.
type LoggingConfig struct {
	Level   string `yaml:"level"`
	File    string `yaml:"file,omitempty"`
	Console bool   `yaml:"console"`
}

// Config is the high-level runtime configuration for the probing engine.
type Config struct {
	Tests      []NetworkTest `yaml:"tests"`
	Logging    LoggingConfig `yaml:"logging"`
	ConfigPath string        `yaml:"-"`
}

func (n *NetworkTest) UnmarshalYAML(value *yaml.Node) error {
	type alias NetworkTest
	var tmp struct {
		alias
		Timeout  string `yaml:"timeout,omitempty"`
		Interval string `yaml:"interval"`
	}

	if err := value.Decode(&tmp); err != nil {
		return fmt.Errorf("failed to decode NetworkTest: %w", err)
	}

	*n = NetworkTest(tmp.alias)

	if tmp.Interval != "" {
		duration, err := time.ParseDuration(tmp.Interval)
		if err != nil {
			return fmt.Errorf("invalid interval duration %s: %w", tmp.Interval, err)
		}
		n.Interval = duration
	}

	if tmp.Timeout != "" {
		duration, err := time.ParseDuration(tmp.Timeout)
		if err != nil {
			return fmt.Errorf("invalid timeout duration %s: %w", tmp.Timeout, err)
		}
		n.Timeout = duration
	}

	return nil
}

