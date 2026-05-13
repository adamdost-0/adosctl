package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

const (
	// ConfigDirPerm and ConfigFilePerm are intentionally restrictive because
	// config.toml can describe authentication posture and may contain secrets
	// if an operator explicitly opts into persistent token storage.
	ConfigDirPerm  os.FileMode = 0700
	ConfigFilePerm os.FileMode = 0600
)

// Config holds the application configuration.
type Config struct {
	Server     string     `mapstructure:"server"`
	Collection string     `mapstructure:"collection"`
	Project    string     `mapstructure:"project"`
	Output     string     `mapstructure:"output"`
	Auth       AuthConfig `mapstructure:"auth"`
	TLS        TLSConfig  `mapstructure:"tls"`
}

type AuthConfig struct {
	Method   string `mapstructure:"method"`
	PAT      string `mapstructure:"pat"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Domain   string `mapstructure:"domain"`
}

type TLSConfig struct {
	CACert             string `mapstructure:"ca_cert"`
	InsecureSkipVerify bool   `mapstructure:"insecure_skip_verify"`
}

// ConfigDir returns the path to the adosctl config directory.
func ConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home directory: %w", err)
	}
	return filepath.Join(home, ".adosctl"), nil
}

// EnsureConfigDir creates the config directory if it doesn't exist.
func EnsureConfigDir() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, ConfigDirPerm); err != nil {
		return "", fmt.Errorf("cannot create config directory: %w", err)
	}
	if err := os.Chmod(dir, ConfigDirPerm); err != nil {
		return "", fmt.Errorf("cannot restrict config directory permissions: %w", err)
	}
	return dir, nil
}

// DefaultConfigPath returns the default config file path.
func DefaultConfigPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.toml"), nil
}

// WriteSecure writes the current Viper config and restricts file permissions.
func WriteSecure(path string) error {
	if err := viper.WriteConfigAs(path); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}
	if err := os.Chmod(path, ConfigFilePerm); err != nil {
		return fmt.Errorf("cannot restrict config file permissions: %w", err)
	}
	return nil
}

// Load reads the current configuration.
func Load() (*Config, error) {
	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}
	return &cfg, nil
}

// ServerURL returns the configured server URL with collection path.
func ServerURL() string {
	server := viper.GetString("server")
	collection := viper.GetString("collection")
	if collection == "" {
		collection = "DefaultCollection"
	}
	return fmt.Sprintf("%s/%s", server, collection)
}

// Validate checks that minimum required configuration is present.
func Validate() error {
	if viper.GetString("server") == "" {
		return fmt.Errorf("server URL not configured: run 'adosctl auth login' or set --server flag")
	}
	return nil
}
