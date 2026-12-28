package report

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Miklakapi/yore/internal/config"
	"github.com/Miklakapi/yore/internal/measure"
)

var december = Month(2026, time.December, time.UTC)

func day(number int) time.Time {
	return time.Date(2026, time.December, number, 0, 0, 0, 0, time.UTC)
}

// fake holds the data of entities by their name.
type fake struct {
	states   map[string]measure.History
	readings map[string]measure.Readings
	err      error
}

func (f fake) States(_ context.Context, m config.Measurement, _ measure.Period) (measure.History, error) {
	return f.states[m.Entity], f.err
}

func (f fake) Readings(_ context.Context, m config.Measurement, _ measure.Period) (measure.Readings, error) {
	return f.readings[m.Entity], f.err
}

func TestBuild(t *testing.T) {
	data := fake{
		states:   map[string]measure.History{"sensor.computer": {{Time: day(22), Value: "online"}, {Time: day(27), Value: "offline"}}},
		readings: map[string]measure.Readings{"sensor.outside": {{Time: day(-3), Value: 4}, {Time: day(5), Value: -2}}},
	}
	measurements := []config.Measurement{
		{Name: "Computer", Type: config.TimeInState, Entity: "sensor.computer", State: "online"},
		{Name: "Coldest", Type: config.Min, Entity: "sensor.outside"},
		{Name: "Missing", Type: config.Usage, Entity: "sensor.energy"},
	}

	report, err := Build(t.Context(), data, measurements, december, day(32))
	if err != nil {
		t.Fatal(err)
	}

	computer, coldest, missing := report.Results[0], report.Results[1], report.Results[2]

	// Data starts on the 22nd, so the daily time is counted over the 10 days since.
	if *computer.Value != (5*24*time.Hour).Seconds() || *computer.PerDay != (12*time.Hour).Seconds() || !computer.Since.Equal(day(22)) {
		t.Errorf("computer = %+v", computer)
	}
	if *coldest.Value != -2 || !coldest.At.Equal(day(5)) || coldest.Since != nil {
		t.Errorf("coldest = %+v", coldest)
	}
	if missing.Value != nil || report.Month != "2026-12" || report.Empty() {
		t.Errorf("report = %+v", report)
	}
}

func TestMinusTakesOneResultOffAnother(t *testing.T) {
	data := fake{readings: map[string]measure.Readings{
		"sensor.plug":  {{Time: day(1), Value: 10}, {Time: day(20), Value: 20}},
		"sensor.power": {{Time: day(30), Value: 100}}, // 100 W for two days are 4.8 kWh.
	}}
	measurements := []config.Measurement{
		{Name: "Rest", Type: config.Usage, Entity: "sensor.plug", Unit: "kWh", Minus: "Server"},
		{Name: "Server", Type: config.Energy, Entity: "sensor.power"},
		{Name: "Untouched", Type: config.Usage, Entity: "sensor.plug", Unit: "kWh", Minus: "Missing"},
		{Name: "Missing", Type: config.Energy, Entity: "sensor.nothing"},
	}

	report, err := Build(t.Context(), data, measurements, december, day(32))
	if err != nil {
		t.Fatal(err)
	}

	rest, server, untouched := report.Results[0], report.Results[1], report.Results[2]
	if *rest.Value != 10-4.8 || *server.Value != 4.8 || server.Unit != "kWh" || *untouched.Value != 10 {
		t.Errorf("rest = %v, server = %v %s, untouched = %v", *rest.Value, *server.Value, server.Unit, *untouched.Value)
	}
}

func TestAMonthInProgressEndsNow(t *testing.T) {
	data := fake{states: map[string]measure.History{"sensor.computer": {{Time: day(1), Value: "online"}}}}
	measurements := []config.Measurement{{Name: "A", Type: config.TimeInState, Entity: "sensor.computer", State: "online"}}

	report, err := Build(t.Context(), data, measurements, december, day(3))
	if err != nil {
		t.Fatal(err)
	}
	if got := *report.Results[0].Value; got != (48 * time.Hour).Seconds() {
		t.Errorf("value = %v", got)
	}
}

func TestAFailedQueryFailsTheReport(t *testing.T) {
	measurements := []config.Measurement{{Name: "A", Type: config.Max, Entity: "sensor.a"}}

	if _, err := Build(t.Context(), fake{err: errors.New("down")}, measurements, december, day(32)); err == nil {
		t.Error("an error was taken for missing data")
	}
}

func TestLessThanADayOfDataIsNotStretchedToADay(t *testing.T) {
	data := fake{states: map[string]measure.History{"sensor.computer": {{Time: day(3), Value: "online"}}}}
	measurements := []config.Measurement{{Name: "A", Type: config.TimeInState, Entity: "sensor.computer", State: "online"}}

	report, err := Build(t.Context(), data, measurements, december, day(3).Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if got := *report.Results[0].PerDay; got != time.Hour.Seconds() {
		t.Errorf("per day = %v", got)
	}
}
