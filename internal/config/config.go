package config

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

const defaultPath = "/etc/yore.yaml"

// Load reads the file at the path, or at the default one when the path is empty.
func Load(path string) (Config, error) {
	var cfg Config

	data, err := read(path)
	if err != nil {
		return cfg, fmt.Errorf("config: %w", err)
	}

	// Unknown fields are errors, so a typo does not silently fall back to a default.
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil && !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("config: %w", err)
	}

	normalize(&cfg)

	if err := validate(cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// Log returns the log settings of the file, or defaults when they are wrong.
// It ignores other mistakes, so that a broken file can still be reported to Loki.
func Log(path string) LogConfig {
	var cfg Config

	data, err := read(path)
	if err == nil {
		_ = yaml.Unmarshal(data, &cfg)
	}

	normalize(&cfg)

	if validateLog(cfg.Log) != nil {
		return LogConfig{Level: "info"}
	}

	return cfg.Log
}

// Only a file that was asked for has to be there, every option has a default.
func read(path string) ([]byte, error) {
	data, err := os.ReadFile(cmp.Or(path, defaultPath))
	if path == "" && errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}

	return data, err
}

func normalize(cfg *Config) {
	cfg.Log.Level = cmp.Or(strings.ToLower(strings.TrimSpace(cfg.Log.Level)), "info")
}

func validate(cfg Config) error {
	return cmp.Or(validateLog(cfg.Log), validateMeasurements(cfg.Measurements))
}

func validateLog(log LogConfig) error {
	var level slog.Level
	if err := level.UnmarshalText([]byte(log.Level)); err != nil {
		return fmt.Errorf("config: log.level must be debug, info, warn or error (got: %q)", log.Level)
	}

	if log.Loki != nil {
		if err := log.Loki.Validate(); err != nil {
			return fmt.Errorf("config: log.loki.%w", err)
		}
	}

	return nil
}
