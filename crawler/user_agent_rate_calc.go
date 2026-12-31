package crawler

import (
	"sync"
	"time"
	"gopkg.in/yaml.v2"
)

// UserAgentThroughputCalculatorConfig represents the configuration for
// UserAgentThroughputCalculator.
type UserAgentThroughputCalculatorConfig struct {
	Interval time.Duration `yaml:"interval"`
}

// LoadConfigFromFile reads and parses a UserAgentThroughputCalculatorConfig from the given file.
func LoadConfigFromFile(filename string) (*UserAgentThroughputCalculatorConfig, error) {
	data, err := ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var config UserAgentThroughputCalculatorConfig
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

// UserAgentThroughputCalculator tracks the request throughput per user-agent
// and reports the requests per second for each agent in the pool.
type UserAgentThroughputCalculator struct {
	mu             sync.Mutex
	agentsThroughput map[string]throughputRecord
	interval       time.Duration // sliding window duration
}

// NewUserAgentThroughputCalculatorFromConfig creates a calculator using the given configuration.
func NewUserAgentThroughputCalculatorFromConfig(config *UserAgentThroughputCalculatorConfig) *UserAgentThroughputCalculator {
	return &UserAgentThroughputCalculator{
		agentsThroughput: make(map[string]throughputRecord),
		interval:         config.Interval,
	}
}

// The rest of the file remains the same...
