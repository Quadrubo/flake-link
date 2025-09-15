package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type Defaults struct {
	Path  string   `yaml:"path"`
	Files []string `yaml:"files"`
}

type Source struct {
	Path     string   `yaml:"path"`
	Defaults Defaults `yaml:"defaults"`
}

type Project struct {
	Name   string   `yaml:"name"`
	Source string   `yaml:"source"`
	Path   string   `yaml:"path"`
	Files  []string `yaml:"files"`
}

type Config struct {
	Sources  map[string]Source `yaml:"sources"`
	Projects []Project         `yaml:"projects"`
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	err := viper.ReadInConfig()
	if err != nil {
		return nil, fmt.Errorf("config: failed to read config file: %w", err)
	}

	var config Config

	err = viper.Unmarshal(&config)

	if err != nil {
		return nil, fmt.Errorf("config: failed to unmarshal config: %w", err)
	}

	if err := SetDefaults(&config); err != nil {
		return nil, fmt.Errorf("config: failed to set defaults: %w", err)
	}

	return &config, nil
}

func SetDefaults(cfg *Config) error {
	for i, project := range cfg.Projects {
		src, ok := cfg.Sources[project.Source]
		if !ok {
			return fmt.Errorf("config: source %q in project %q is not defined", project.Source, project.Name)
		}

		if project.Path == "" {
			if src.Defaults.Path != "" {
				cfg.Projects[i].Path = src.Defaults.Path
			} else {
				return fmt.Errorf("config: project %q is missing path and no default path is set", project.Name)
			}
		}

		if len(project.Files) == 0 && len(src.Defaults.Files) > 0 {
			cfg.Projects[i].Files = append([]string(nil), src.Defaults.Files...)
		}
	}

	return nil
}
