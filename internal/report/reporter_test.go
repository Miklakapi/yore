package report

import (
	"errors"
	"io/fs"
	"testing"
	"time"

	"github.com/Miklakapi/yore/internal/config"
	"github.com/Miklakapi/yore/internal/measure"
)

// memory keeps the reports by month.
type memory map[string]Report

func (m memory) Report(month string) (Report, error) {
	report, found := m[month]
	if !found {
		return report, fs.ErrNotExist
	}
	return report, nil
}

func (m memory) SaveReport(report Report) error {
	m[report.Month] = report
	return nil
}

func reporter(t *testing.T, data fake) Reporter {
	return Reporter{
		Data:         data,
		Archive:      memory{},
		Measurements: []config.Measurement{{Name: "A", Type: config.Max, Entity: "sensor.a"}},
		Hour:         9,
	}
}

func TestTheLastMonthIsReportedOnceItIsDue(t *testing.T) {
	data := fake{readings: map[string]measure.Readings{"sensor.a": {{Time: day(3), Value: 1}}}}
	r := reporter(t, data)
	january := time.Date(2027, time.January, 1, 8, 0, 0, 0, time.UTC)

	if err := r.reportLastMonth(t.Context(), january); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Archive.Report("2026-12"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("reported before the time: %v", err)
	}

	for _, now := range []time.Time{january.Add(time.Hour), january.AddDate(0, 0, 10)} {
		if err := r.reportLastMonth(t.Context(), now); err != nil {
			t.Fatal(err)
		}
	}
	report, err := r.Archive.Report("2026-12")
	if err != nil || !report.CreatedAt.Equal(january.Add(time.Hour)) {
		t.Errorf("Report() = %+v, %v", report, err)
	}
}

func TestNothingIsSavedWithoutData(t *testing.T) {
	for name, data := range map[string]fake{"no data": {}, "failure": {err: errors.New("down")}} {
		r := reporter(t, data)

		if _, err := r.create(t.Context(), december, day(32), "visit"); err == nil {
			t.Errorf("%s: no error", name)
		}
		if _, err := r.Archive.Report("2026-12"); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: something was saved: %v", name, err)
		}
	}
}
