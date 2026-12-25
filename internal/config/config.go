// Package config handles loading and persisting lockness settings.
//
// The configuration is a single TOML file holding the user's model
// connections and UI preferences. Its location follows the XDG Base
// Directory specification and can be overridden for tests with the
// LOCKNESS_CONFIG environment variable.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

const (
	// Environment variable name that holds the lockness config.
	CONFIGURATION_PATH    string      = "LOCKNESS_CONFIG"
	DEFAULT_IP            string      = "127.0.0.1"
	DEFAULT_PORT          int         = 11434
	PERMISSION_WRITE_FILE os.FileMode = 0o644
	PERMISSION_MKDIR      os.FileMode = 0o755
)

// Connection describes one OpenAI-compatible endpoint exposed by an
// inference server (Ollama, LM Studio, vLLM, llama.cpp server, ...).
type Connection struct {
	// Name is the identifier used to select the connection.
	Name string `toml:"name"`
	// IP is the hostname or IP address of the inference server.
	IP string `toml:"ip"`
	// Port is the TCP port on which the inference server listens.
	Port int `toml:"port"`
}

// URL returns the base URL of the connection's OpenAI-compatible API.
func (c Connection) URL() string {
	return fmt.Sprintf("http://%s:%d/v1", c.IP, c.Port)
}

// Config is the root of the user configuration file.
type Config struct {
	// Active is the name of the connection used for new chats.
	Active string `toml:"active"`
	// Connections contains the available inference endpoints.
	Connections []Connection `toml:"connections"`
}

// Default returns the configuration used when no file exists yet.
func Default() Config {
	return Config{
		Active: "localhost",
		Connections: []Connection{
			{Name: "localhost", IP: DEFAULT_IP, Port: DEFAULT_PORT},
		},
	}
}

// Path returns the location of the configuration file.
func Path() (string, error) {
	if p := os.Getenv(CONFIGURATION_PATH); p != "" {
		return p, nil
	}

	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("Resolve user config dir: %w", err)
	}
	return filepath.Join(dir, "lockness", "config.toml"), nil
}

// Load reads the configuration file. When the file does not exist yet it
// returns Default without creating anything: the file is written on the
// first explicit change made from the settings pane.
func Load() (Config, error) {
	path, err := Path()
	if err != nil {
		return Config{}, err
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("read %s: %w", path, err)
	}

	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", path, err)
	}
	return cfg, nil
}

// Save writes cfg to the configuration file, creating parent directories
// as needed.
func Save(cfg Config) error {
	path, err := Path()
	if err != nil {
		return err
	}

	data, err := toml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), PERMISSION_MKDIR); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, data, PERMISSION_WRITE_FILE); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// Connection returns the connection with the given name.
func (c Config) Connection(name string) (Connection, error) {
	for _, conn := range c.Connections {
		if conn.Name == name {
			return conn, nil
		}
	}
	return Connection{}, fmt.Errorf("unknown connection %q", name)
}
