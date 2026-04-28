package config

import (
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	DataDir    string         `koanf:"data_dir"`
	DatabasePath string         `koanf:"database_path"`
	Embeddings   EmbeddingsConfig `koanf:"embeddings"`
	Layers       LayersConfig     `koanf:"layers"`
	Synthesis    SynthesisConfig `koanf:"synthesis"`
}

type EmbeddingsConfig struct {
	Provider  string `koanf:"provider"`
	ModelPath string `koanf:"model_path"`
	APIURL    string `koanf:"api_url"`
	APIKey    string `koanf:"api_key"`
	Model     string `koanf:"model"`
	Dimensions int    `koanf:"dimensions"`
}

type LayersConfig struct {
	Hot  HotLayerConfig
	Warm WarmLayerConfig
	Cold ColdLayerConfig
}

type HotLayerConfig struct {
	TTL         string `koanf:"ttl"`
	MaxEpisodes int `koanf:"max_episodes"`
}
type WarmLayerConfig struct {
	MaxFacts     int `koanf:"max_facts"`
	MaxRevisions int `koanf:"max_revisions"`
}
type ColdLayerConfig struct {
	ImportanceThreshold int `koanf:"importance_threshold"`
}
type SynthesisConfig struct {
	HotToWarmThreshold  int `koanf:"hot_to_warm_threshold"`
	WarmToColdRevisions int `koanf:"warm_to_cold_revisions"`
	BatchSize           int `koanf:"batch_size"`
}

func Default() *Config {
	home, _ := os.UserHomeDir()
	dataDir := filepath.Join(home, ".gnostor")
	
	return &Config{
		DataDir:    dataDir,
		DatabasePath: filepath.Join(dataDir, "mnemos.db"),
		Embeddings: EmbeddingsConfig{
			Provider:   "noop",
			Dimensions: 384,
		},
		Layers: LayersConfig{
			Hot: HotLayerConfig{
				TTL:         "168h",
				MaxEpisodes: 10000,
			},
			Warm: WarmLayerConfig{
				MaxFacts:     10000,
				MaxRevisions: 20,
			},
			Cold: ColdLayerConfig{
				ImportanceThreshold: 7,
			},
		},
		Synthesis: SynthesisConfig{
			HotToWarmThreshold:  5,
			WarmToColdRevisions: 3,
			BatchSize:           50,
		},
	}
}

func Load() (*Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	configPath := filepath.Join(home, ".gnostor", "mnemos.yaml")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return Default(), nil
	}

	return Default(), nil
}
