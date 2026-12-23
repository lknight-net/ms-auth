package config

import (
	"fmt"
	"os"
	"time"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	App struct {
		Name    string `yaml:"name"`
		Version string `yaml:"version"`
	} `yaml:"app"`
	Logger struct {
		Level string `yaml:"level"`
	} `yaml:"logger"`
	JWT struct {
		Secret              string        `yaml:"secret"`
		AccessTokenExpired  time.Duration `yaml:"access_exp"`
		RefreshTokenExpired time.Duration `yaml:"refresh_exp"`
	} `yaml:"jwt"`
	Http struct {
		Port         string        `yaml:"port"`
		IdleTimeout  time.Duration `yaml:"idle_timeout"`
		ReadTimeout  time.Duration `yaml:"read_timeout"`
		WriteTimeout time.Duration `yaml:"write_timeout"`
	} `yaml:"http"`
	Database struct {
		Host         string        `yaml:"host"`
		Port         string        `yaml:"port"`
		User         string        `yaml:"user"`
		Password     string        `yaml:"password"`
		DatabaseName string        `yaml:"database_name"`
		MaxConns     int32         `yaml:"max_conns"`
		MinConns     int32         `yaml:"min_conns"`
		MaxIdleConns time.Duration `yaml:"max_idle_conns"`
		MaxLifeTime  time.Duration `yaml:"max_life_time"`
	} `yaml:"database"`
	Argon struct {
		Time       uint32 `yaml:"time"`
		Memory     uint32 `yaml:"memory"`
		Threads    uint8  `yaml:"threads"`
		KeyLength  uint32 `yaml:"key_length"`
		SaltLength uint32 `yaml:"salt_length"`
	} `yaml:"argon"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config/config.go/LoadConfig - ReadFile, error read file: %w", err)
	}

	var cfg Config

	if err := yaml.Load(data, &cfg); err != nil {
		return nil, fmt.Errorf("config/config.go/LoadConfig - yaml.Load, error load config file: %w", err)
	}
	return &cfg, nil

}

func (c *Config) PrintlnString() {
	str := fmt.Sprintf("App:\n\tName: %s\n\tVersion: %s\n", c.App.Name, c.App.Version)
	fmt.Println(str)
}
