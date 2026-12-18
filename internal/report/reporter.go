package report

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"time"

	"github.com/Miklakapi/yore/internal/config"
	"github.com/Miklakapi/yore/internal/measure"
)

const (
	checkEvery = time.Minute
	retryAfter = time.Hour // Failures are logged as warnings, which may alert someone.
)

// ErrNoData means that nothing was saved, because no measurement has any data.
var ErrNoData = errors.New("no data for this month")

// Archive keeps one report for every month.
type Archive interface {
	// Report returns an error matching fs.ErrNotExist when the month has none.
	Report(month string) (Report, error)
	SaveReport(Report) error
}

type Reporter struct {
	Data         Data
	Archive      Archive
	Measurements []config.Measurement
	Hour, Minute int // On the 1st, when the last month is reported.
}

// Generate builds the report of the period and saves it in place of an older one.
func (r Reporter) Generate(ctx context.Context, period measure.Period, now time.Time) (Report, error) {
	report, err := Build(ctx, r.Data, r.Measurements, period, now)
	if err != nil {
		return Report{}, err
	}
	if report.Empty() {
		return Report{}, ErrNoData
	}

	return report, r.Archive.SaveReport(report)
}

// Run reports every month once it is over, until the context ends.
func (r Reporter) Run(ctx context.Context) {
	for {
		wait := checkEvery

		switch err := r.reportLastMonth(ctx, time.Now()); {
		case errors.Is(err, ErrNoData):
			wait = retryAfter
		case err != nil && ctx.Err() == nil:
			slog.Warn("report not created", "error", err)
			wait = retryAfter
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

// reportLastMonth does nothing before the scheduled time or when the report exists.
func (r Reporter) reportLastMonth(ctx context.Context, now time.Time) error {
	due := time.Date(now.Year(), now.Month(), 1, r.Hour, r.Minute, 0, 0, now.Location())
	if now.Before(due) {
		return nil
	}

	period := Month(now.Year(), now.Month()-1, now.Location())

	_, err := r.Archive.Report(period.Start.Format(monthFormat))
	if !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	report, err := r.Generate(ctx, period, now)
	if err != nil {
		return err
	}

	slog.Info("report ready", "month", report.Month, "trigger", "schedule")

	return nil
}
