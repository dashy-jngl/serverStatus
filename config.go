package main

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Check struct {
	Type    string `yaml:"type"`
	Url    string `yaml:"url"`
}

type Server struct {
	Name   string  `yaml:"name"`
	Host   string  `yaml:"host"`
	Checks []Check `yaml:"checks"`
}

type Config struct {
	Servers []Server `yaml:"servers"`
}

func LoadConfig() (Config, error) {
	home, _ := os.UserHomeDir()
	path := filepath.Join(home, ".config", "serverStatus", "config.yaml")

	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	var cfg Config
	err = yaml.Unmarshal(data, &cfg)
	return cfg, err
}