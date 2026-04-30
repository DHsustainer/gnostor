package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	DataDir      string           `yaml:"data_dir"      koanf:"data_dir"`
	DatabasePath string           `yaml:"database_path" koanf:"database_path"`
	Embeddings   EmbeddingsConfig `yaml:"embeddings"    koanf:"embeddings"`
	Layers       LayersConfig     `yaml:"layers"        koanf:"layers"`
	Synthesis    SynthesisConfig  `yaml:"synthesis"     koanf:"synthesis"`
}

type EmbeddingsConfig struct {
	Provider   string `yaml:"provider"    koanf:"provider"`
	ModelPath  string `yaml:"model_path"  koanf:"model_path"`
	APIURL     string `yaml:"api_url"     koanf:"api_url"`
	APIKey     string `yaml:"api_key"     koanf:"api_key"`
	Model      string `yaml:"model"       koanf:"model"`
	Dimensions int    `yaml:"dimensions"  koanf:"dimensions"`
}

type LayersConfig struct {
	Hot  HotLayerConfig  `yaml:"hot"`
	Warm WarmLayerConfig `yaml:"warm"`
	Cold ColdLayerConfig `yaml:"cold"`
}

type HotLayerConfig struct {
	TTL         string `yaml:"ttl"          koanf:"ttl"`
	MaxEpisodes int    `yaml:"max_episodes" koanf:"max_episodes"`
}

type WarmLayerConfig struct {
	MaxFacts     int `yaml:"max_facts"     koanf:"max_facts"`
	MaxRevisions int `yaml:"max_revisions" koanf:"max_revisions"`
}

type ColdLayerConfig struct {
	ImportanceThreshold int `yaml:"importance_threshold" koanf:"importance_threshold"`
}

type SynthesisConfig struct {
	HotToWarmThreshold  int `yaml:"hot_to_warm_threshold"  koanf:"hot_to_warm_threshold"`
	WarmToColdRevisions int `yaml:"warm_to_cold_revisions" koanf:"warm_to_cold_revisions"`
	BatchSize           int `yaml:"batch_size"             koanf:"batch_size"`
}

func Default() *Config {
	home, _ := os.UserHomeDir()
	dataDir := filepath.Join(home, ".gnostor")

	return &Config{
		DataDir:      dataDir,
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

// Load reads ~/.gnostor/mnemos.yaml and merges it with defaults.
// Fields missing from the file keep their default values.
func Load() (*Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	configPath := filepath.Join(home, ".gnostor", "mnemos.yaml")

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return Default(), nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", configPath, err)
	}

	// Start from defaults so missing YAML keys keep their default values.
	cfg := Default()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", configPath, err)
	}

	// Re-derive DatabasePath if only DataDir was overridden.
	defaultPath := filepath.Join(home, ".gnostor", "mnemos.db")
	if cfg.DatabasePath == defaultPath && cfg.DataDir != filepath.Join(home, ".gnostor") {
		cfg.DatabasePath = filepath.Join(cfg.DataDir, "mnemos.db")
	}

	return cfg, nil
}
