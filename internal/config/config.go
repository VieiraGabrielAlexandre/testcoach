package config

import (
	"gopkg.in/yaml.v3"
	"os"
)

// internal/config/config.go
type Target struct {
	Name        string   `yaml:"name"`
	Runner      string   `yaml:"runners"`
	Cmd         []string `yaml:"cmd"`
	CoverageMin int      `yaml:"coverage_min"`
}

type Config struct {
	Project string   `yaml:"project"`
	Targets []Target `yaml:"targets"`
}

func Load(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var c Config
	if err := yaml.Unmarshal(b, &c); err != nil {
		return c, err
	}
	return c, nil
}

func (c Config) Only(name string) []Target {
	for _, t := range c.Targets {
		if t.Name == name {
			return []Target{t}
		}
	}
	return nil
}
