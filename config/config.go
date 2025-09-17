package config

import (
	"os"

	yamlv2 "gopkg.in/yaml.v2"
)

type Config struct {
	Server struct {
		Name string `yaml:"name"`
		Port string `yaml:"port"`
	} `yaml:"server"`

	DB struct {
		URL string `yaml:"url"`
	} `yaml:"db"`
}

func LoadConfig(path string) (*Config, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	err = yamlv2.Unmarshal(file, &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}
