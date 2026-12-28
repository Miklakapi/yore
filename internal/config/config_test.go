package config

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

const influx = "influxdb: {url: http://influx:8086, org: home, bucket: data}\n"

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "yore.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDefaults(t *testing.T) {
	cfg, err := Load(write(t, ""))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Database != "/data/yore.db" || cfg.Schedule != "09:00" || cfg.Log.Level != "info" || cfg.Log.Loki != nil {
		t.Errorf("defaults = %+v", cfg)
	}
}

func TestAnAskedForFileHasToBeThere(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
		t.Error("a missing file was accepted")
	}
}

func TestValidation(t *testing.T) {
	tests := []struct {
		content string
		valid   bool
	}{
		{"lgo: {}\n", false},
		{"login_attempts: -2\n", false},
		{"trusted_proxies: [192.168.1.10, 172.16.0.0/12]\n", true},
		{"trusted_proxies: [proxy]\n", false},
		{"schedule: \"9 rano\"\n", false},
		{"influxdb: {url: influx, org: home, bucket: data}\n", false},
		{"influxdb: {url: http://influx:8086}\n", false},
		{"measurements:\n  - {name: A, type: min, entity: sensor.outside}\n", false},
		{"log:\n  level: loud\n", false},
		{"log:\n  loki:\n    url: https://loki.example/loki/api/v1/push\n", true},
		{"log:\n  loki:\n    url: loki.example\n", false},
	}

	for _, test := range tests {
		if _, err := Load(write(t, test.content)); (err == nil) != test.valid {
			t.Errorf("%q: valid = %v, error: %v", test.content, test.valid, err)
		}
	}
}

func TestMeasurements(t *testing.T) {
	tests := []struct {
		measurement string
		valid       bool
	}{
		{"type: time_in_state, entity: sensor.computer, state: online", true},
		{"type: count, entity: switch.lamp, state: on", true},
		{"type: transition, entity: person.john, from: home, to: Work, limit: 2h", true},
		{"type: usage, entity: sensor.fridge_energy, unit: kWh", true},
		{"type: min, entity: sensor.outside_temperature", true},
		{"type: max, source: {measurement: vulnerabilities, field: urgent}", true},
		{"type: max, source: {bucket: dredge, measurement: v, field: urgent, tags: {app: slate}}", true},
		{"type: max", false},
		{"type: max, entity: sensor.a, source: {measurement: v, field: urgent}", false},
		{"type: max, source: {measurement: vulnerabilities}", false},
		{"type: energy, entity: sensor.ups_power", true},
		{"type: energy, entity: sensor.ups_power, unit: Wh", false},
		{"type: median, entity: sensor.outside_temperature", false},
		{"type: min, entity: outside_temperature", false},
		{"type: time_in_state, entity: sensor.computer", false},
		{"type: min, entity: sensor.outside_temperature, state: on", false},
		{"type: transition, entity: person.john, from: home, to: Work", false},
		{"type: transition, entity: person.john, from: home, to: Work, limit: -1h", false},
		{"type: count, entity: switch.lamp, state: on, unit: kWh", false},
		{"type: time_in_state, any: [{entity: sensor.computer, state: online}, {entity: switch.lamp, state: on}]", true},
		{"type: count, any: [{entity: switch.lamp, state: on}]", false},
		{"type: time_in_state, state: on, any: [{entity: switch.lamp, state: on}]", false},
		{"type: time_in_state, any: [{entity: switch.lamp}]", false},
		{"type: time_in_state, any: [{state: on}]", false},
		{"type: time_in_state, entity: sensor.computer, state: online, gap: 0s", true},
		{"type: time_in_state, any: [{entity: switch.lamp, state: on}], gap: 30s", true},
		{"type: time_in_state, entity: sensor.computer, state: online, gap: -1m", false},
		{"type: count, entity: switch.lamp, state: on, gap: 5m", false},
	}

	for _, test := range tests {
		content := influx + "measurements:\n  - {name: A, " + test.measurement + "}\n"
		if _, err := Load(write(t, content)); (err == nil) != test.valid {
			t.Errorf("%q: valid = %v, error: %v", test.measurement, test.valid, err)
		}
	}
}

func TestMinus(t *testing.T) {
	const others = `
  - {name: Server, type: energy, entity: sensor.ups_power}
  - {name: Water, type: usage, entity: sensor.water, unit: l}
  - {name: Rest, type: usage, entity: sensor.rest, unit: kWh, minus: Server}
`
	tests := []struct {
		measurement string
		valid       bool
	}{
		{"type: usage, entity: sensor.plug, unit: kWh, minus: Server", true},
		{"type: usage, entity: sensor.plug, unit: kWh, minus: Nobody", false},
		{"type: usage, entity: sensor.plug, unit: kWh, minus: A", false},
		{"type: usage, entity: sensor.plug, unit: kWh, minus: Water", false},
		{"type: usage, entity: sensor.plug, unit: kWh, minus: Rest", false},
		{"type: energy, entity: sensor.plug, minus: Server", false},
	}

	for _, test := range tests {
		content := influx + "measurements:" + others + "  - {name: A, " + test.measurement + "}\n"
		if _, err := Load(write(t, content)); (err == nil) != test.valid {
			t.Errorf("%q: valid = %v, error: %v", test.measurement, test.valid, err)
		}
	}
}

func TestMeasurementNamesAreRequiredAndUnique(t *testing.T) {
	const entry = "  - {name: %q, type: max, entity: sensor.outside_temperature}\n"

	for _, names := range [][]string{{""}, {"A", "A"}} {
		content := influx + "measurements:\n"
		for _, name := range names {
			content += fmt.Sprintf(entry, name)
		}

		if _, err := Load(write(t, content)); err == nil {
			t.Errorf("names %q were accepted", names)
		}
	}
}

func TestLogSurvivesMistakesElsewhere(t *testing.T) {
	log := Log(write(t, "lgo: x\nlog:\n  loki:\n    url: https://loki.example\n"))

	if log.Loki == nil || log.Level != "info" {
		t.Errorf("Log() = %+v", log)
	}
}
