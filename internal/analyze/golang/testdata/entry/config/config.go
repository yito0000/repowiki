// Package config loads the configuration.
package config

import (
	"os"

	"github.com/spf13/viper"
)

// Config is the configuration of the server.
type Config struct {
	Server ServerConfig `yaml:"server"`
	Debug  bool         `yaml:"debug" default:"false"`
	Secret string       `yaml:"-"`
}

// ServerConfig configures the listener.
type ServerConfig struct {
	Port int `yaml:"port" default:"8080"`
}

// Load reads the configuration.
func Load() (*Config, error) {
	var c Config
	if err := viper.Unmarshal(&c); err != nil {
		return nil, err
	}
	viper.SetDefault("server.port", 8080)
	_ = viper.GetInt("server.port")
	key := os.Args[0]
	_ = viper.GetString(key)
	_ = viper.GetString(key)
	return &c, nil
}
