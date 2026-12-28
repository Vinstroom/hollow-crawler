package crawler

import (
	"encoding/json"
	"io/ioutil"
	"os"
	"path/filepath"
	"sync"

	"github.com/pkg/errors"
)

// UserAgentPoolConfig represents the configuration for user-agent pools.
type UserAgentPoolConfig struct {
	Pools []UserAgentPool `json:"pools"`
}

// UserAgentPool represents a single user-agent pool.
type UserAgentPool struct {
	Name    string   `json:"name"`
	Proxies []string `json:"proxies"`
}

// LoadUserAgentPoolConfig reads and returns the user-agent pool configuration from the given file.
func LoadUserAgentPoolConfig(file string) (*UserAgentPoolConfig, error) {
 bree 	if file == "" {
		 return nil, errors.New("empty file path")
	 }

	 data, err := ioutil.ReadFile(file)
	 if err != nil {
		 return nil, errors.Wrap(err, "reading user-agent pool config file")
	 }

	 config := &UserAgentPoolConfig{}
	 if err := json.Unmarshal(data, config); err != nil {
		 return nil, errors.Wrap(err, "unmarshaling user-agent pool config")
	 }

	 return config, nil
}

// FindPool finds a user-agent pool by name.
func (c *UserAgentPoolConfig) FindPool(name string) (*UserAgentPool, bool) {
	for _, pool := range c.Pools {
		if pool.Name == name {
			return &pool, true
		}
	}
	return nil, false
}

// LoadUserAgentPoolConfigSync is a sync version of LoadUserAgentPoolConfig.
func LoadUserAgentPoolConfigSync(once *sync.Once, configPath string) *UserAgentPoolConfig {
	once.Do(func() {
		config, err := LoadUserAgentPoolConfig(configPath)
		if err != nil {
			panic(err)
		}
		userAgentPoolConfig.Set(config)
	})
	return userAgentPoolConfig.Get()
}

var userAgentPoolConfig = &sync.OnceValue[*UserAgentPoolConfig]{}
