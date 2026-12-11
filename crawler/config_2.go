package crawler

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	Deduplication struct {
		MaxScore  int           `json:"max_score"`
		ExpiryDuration string `json:"expiry_duration"`
	} `json:"deduplication"`
	Export struct {
		Format string `json:"format"`
	} `json:"export"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
