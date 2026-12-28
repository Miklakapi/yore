package config

import (
	"time"

	"github.com/Miklakapi/lokislog"
	"github.com/Miklakapi/weblogin"
)

type Config struct {
	Listen       string        `yaml:"listen"`   // Default :8080.
	Database     string        `yaml:"database"` // SQLite file. Default /data/yore.db.
	Schedule     string        `yaml:"schedule"` // HH:MM on the 1st, when the last month is reported. Default 09:00.
	Log          LogConfig     `yaml:"log"`
	InfluxDB     *InfluxDB     `yaml:"influxdb"`     // Required when there are measurements.
	Measurements []Measurement `yaml:"measurements"` // In the order of the report.

	Login weblogin.Config `yaml:",inline"` // login_attempts, block_for and trusted_proxies.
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

// Source picks series of InfluxDB. When more of them match, their numbers are added up
// at every moment they were written.
type Source struct {
	Bucket      string            `yaml:"bucket"` // Default influxdb.bucket.
	Measurement string            `yaml:"measurement"`
	Field       string            `yaml:"field"`
	Tags        map[string]string `yaml:"tags"` // Optional.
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
	Energy      MeasurementType = "energy" // The kWh of a power in watts.
)

type Measurement struct {
	Name string          `yaml:"name"` // Shown in the report and compared between months.
	Type MeasurementType `yaml:"type"`

	// The data comes from one of the two.
	Entity string  `yaml:"entity"` // As in Home Assistant, e.g. sensor.computer.
	Source *Source `yaml:"source"` // Any other series.

	// time_in_state may watch several things instead, and count the time any of them is in its state.
	Any []Condition `yaml:"any"`
	// time_in_state: a break no longer than this does not end a session. See SessionGap.
	Gap *time.Duration `yaml:"gap"`

	State string        `yaml:"state"` // time_in_state and count.
	From  string        `yaml:"from"`  // transition.
	To    string        `yaml:"to"`    // transition.
	Limit time.Duration `yaml:"limit"` // transition: a longer trip does not count.
	Unit  string        `yaml:"unit"`  // usage, min, max and average. Optional.
	// usage: the name of another usage or energy, whose result is taken off this one.
	Minus string `yaml:"minus"`
}

const defaultGap = 5 * time.Minute

// ResultUnit is the unit of the result. Energy always comes in kWh.
func (m Measurement) ResultUnit() string {
	if m.Type == Energy {
		return "kWh"
	}

	return m.Unit
}

// SessionGap is the gap of the measurement. A pointer tells "gap: 0s" from no gap given.
func (m Measurement) SessionGap() time.Duration {
	if m.Gap == nil {
		return defaultGap
	}

	return *m.Gap
}

// Condition is met while an entity, or a source, is in the state.
type Condition struct {
	Entity string  `yaml:"entity"`
	Source *Source `yaml:"source"`
	State  string  `yaml:"state"`
}
