package report

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/Miklakapi/yore/internal/measure"
)

var (
	ErrFuture  = errors.New("this month has not started")
	ErrNotOver = errors.New("this month is not over")
)

// LostError stops a regeneration that would drop numbers the old report has.
type LostError struct {
	Names []string
}

func (e LostError) Error() string {
	return "the new report has no data for: " + strings.Join(e.Names, ", ")
}

// View returns the report of the period, creating it when the month is over and has none.
// The month in progress is only a preview, which is not saved.
func (r Reporter) View(ctx context.Context, period measure.Period, now time.Time) (report Report, preview bool, err error) {
	switch {
	case period.Start.After(now):
		return Report{}, false, ErrFuture

	case now.Before(period.End):
		report, err = Build(ctx, r.Data, r.Measurements, period, now)
		if err == nil && report.Empty() {
			err = ErrNoData
		}
		return report, true, err
	}

	report, err = r.Archive.Report(period.Start.Format(monthFormat))
	if errors.Is(err, fs.ErrNotExist) {
		report, err = r.create(ctx, period, now, "visit")
	}

	return report, false, err
}

// Regenerate replaces the report of a month that is over. The old one stays when
// the new one fails, and, unless forced, when the new one has less in it.
func (r Reporter) Regenerate(ctx context.Context, period measure.Period, now time.Time, force bool) (Report, error) {
	if now.Before(period.End) {
		return Report{}, ErrNotOver
	}

	old, err := r.Archive.Report(period.Start.Format(monthFormat))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Report{}, err
	}

	report, err := Build(ctx, r.Data, r.Measurements, period, now)
	if err != nil {
		return Report{}, err
	}
	if report.Empty() {
		return Report{}, ErrNoData
	}
	if names := lost(old, report); len(names) > 0 && !force {
		return Report{}, LostError{names}
	}

	return report, r.save(report, "regenerate")
}

func (r Reporter) create(ctx context.Context, period measure.Period, now time.Time, trigger string) (Report, error) {
	report, err := Build(ctx, r.Data, r.Measurements, period, now)
	if err != nil {
		return Report{}, err
	}
	if report.Empty() {
		return Report{}, ErrNoData
	}

	return report, r.save(report, trigger)
}

func (r Reporter) save(report Report, trigger string) error {
	if err := r.Archive.SaveReport(report); err != nil {
		return err
	}

	slog.Info("report ready", "month", report.Month, "trigger", trigger)

	return nil
}

// lost names the measurements that have a number in the old report but not in the new one.
func lost(old, report Report) []string {
	var names []string

	for _, before := range old.Results {
		kept := slices.ContainsFunc(report.Results, func(now Result) bool {
			return now.Name == before.Name && now.Value != nil
		})
		if before.Value != nil && !kept {
			names = append(names, before.Name)
		}
	}

	return names
}
