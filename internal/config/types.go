package config

import "github.com/Miklakapi/lokislog"

type Config struct {
	Log LogConfig `yaml:"log"`
}

// Only Loki is filtered by the level. The container log gets everything.
type LogConfig struct {
	Level string           `yaml:"level"` // debug, info, warn or error. Default info.
	Loki  *lokislog.Config `yaml:"loki"`  // Missing means logs stay in the container.
}
