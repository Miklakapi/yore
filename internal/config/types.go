package config

import (
	"time"

	"github.com/Miklakapi/lokislog"
)

type Config struct {
	Log          LogConfig     `yaml:"log"`
	InfluxDB     *InfluxDB     `yaml:"influxdb"`     // Required when there are measurements.
	Measurements []Measurement `yaml:"measurements"` // In the order of the report.
}

// Only Loki is filtered by the level. The container log gets everything.
type LogConfig struct {
	Level string           `yaml:"level"` // debug, info, warn or error. Default info.
	Loki  *lokislog.Config `yaml:"loki"`  // Missing means logs stay in the container.
}

// The token comes from YORE_INFLUXDB_TOKEN, so the file holds no secrets.
type InfluxDB struct {
	URL    string `yaml:"url"`
	Org    string `yaml:"org"`
	Bucket string `yaml:"bucket"`
}

type MeasurementType string

const (
	TimeInState MeasurementType = "time_in_state" // How long the entity was in the state.
	Count       MeasurementType = "count"         // How many times the entity entered the state.
	Transition  MeasurementType = "transition"    // Trips from one state to another, with only other states in between.
	Usage       MeasurementType = "usage"         // How much a counter grew.
	Min         MeasurementType = "min"
	Max         MeasurementType = "max"
	Average     MeasurementType = "average"
)

type Measurement struct {
	Name   string          `yaml:"name"` // Shown in the report and compared between months.
	Type   MeasurementType `yaml:"type"`
	Entity string          `yaml:"entity"` // As in Home Assistant, e.g. sensor.computer.

	State string        `yaml:"state"` // time_in_state and count.
	From  string        `yaml:"from"`  // transition.
	To    string        `yaml:"to"`    // transition.
	Limit time.Duration `yaml:"limit"` // transition: a longer trip does not count.
	Unit  string        `yaml:"unit"`  // usage, min, max and average. Optional.
}
