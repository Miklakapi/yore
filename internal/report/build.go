package report

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/Miklakapi/yore/internal/config"
	"github.com/Miklakapi/yore/internal/measure"
)

const monthFormat = "2006-01"

// Data is where the history of the measurements comes from.
type Data interface {
	States(context.Context, config.Measurement, measure.Period) (measure.History, error)
	Readings(context.Context, config.Measurement, measure.Period) (measure.Readings, error)
}

// Month is the period of a calendar month in the time zone of the location.
func Month(year int, month time.Month, location *time.Location) measure.Period {
	start := time.Date(year, month, 1, 0, 0, 0, 0, location)

	return measure.Period{Start: start, End: start.AddDate(0, 1, 0)}
}

// Build measures the period, up to now when it is not over yet. Any failed query
// fails the whole report, so that an error is never saved as missing data.
func Build(ctx context.Context, data Data, measurements []config.Measurement,
	period measure.Period, now time.Time) (Report, error) {

	report := Report{Month: period.Start.Format(monthFormat), CreatedAt: now}
	if now.Before(period.End) {
		period.End = now
	}

	for _, m := range measurements {
		result, err := evaluate(ctx, data, m, period)
		if err != nil {
			return Report{}, fmt.Errorf("%s: %w", m.Name, err)
		}
		report.Results = append(report.Results, result)
	}
	report.subtract(measurements)

	return report, nil
}

// subtract takes results off the ones that have a minus. Results are in the order of the measurements.
// What the other one has no data for stays in.
func (r *Report) subtract(measurements []config.Measurement) {
	for i, m := range measurements {
		other := slices.IndexFunc(measurements, func(o config.Measurement) bool { return o.Name == m.Minus })
		if m.Minus == "" || r.Results[i].Value == nil || r.Results[other].Value == nil {
			continue
		}

		r.Results[i].Value = number(max(0, *r.Results[i].Value-*r.Results[other].Value))
	}
}

var stateTypes = []config.MeasurementType{config.TimeInState, config.Count, config.Transition}

func evaluate(ctx context.Context, data Data, m config.Measurement, period measure.Period) (Result, error) {
	result := Result{Name: m.Name, Type: m.Type, Unit: m.ResultUnit()}

	if slices.Contains(stateTypes, m.Type) {
		if len(m.Any) > 0 {
			m.State = measure.Met
		}

		history, err := states(ctx, data, m, period)
		if since, covered := history.Since(period); err == nil && covered {
			result.startAt(since, period)
			result.fromStates(m, history, period, since)
		}

		return result, err
	}

	readings, err := data.Readings(ctx, m, period)
	if since, covered := readings.Since(period); err == nil && covered {
		result.startAt(since, period)
		result.fromReadings(m, readings, period)
	}

	return result, err
}

// states returns the history of the measurement, merged when it watches several things.
func states(ctx context.Context, data Data, m config.Measurement, period measure.Period) (measure.History, error) {
	if len(m.Any) == 0 {
		return data.States(ctx, m, period)
	}

	var watched []measure.Watched
	for _, condition := range m.Any {
		history, err := data.States(ctx, config.Measurement{Entity: condition.Entity, Source: condition.Source}, period)
		if err != nil {
			return nil, err
		}
		watched = append(watched, measure.Watched{History: history, State: condition.State})
	}

	return measure.AnyOf(watched), nil
}

func (r *Result) startAt(since time.Time, period measure.Period) {
	if since.After(period.Start) {
		r.Since = &since
	}
}

func (r *Result) fromStates(m config.Measurement, history measure.History, period measure.Period, since time.Time) {
	switch m.Type {
	case config.TimeInState:
		total := measure.TimeInState(history, m.State, period).Seconds()
		days := max(1, period.End.Sub(since).Hours()/24) // A few hours of data say little about a whole day.
		r.Value, r.PerDay = number(total), number(total/days)

		if longest, found := measure.LongestSession(history, m.State, m.SessionGap(), period); found {
			r.Longest, r.At = number(longest.Value.Seconds()), &longest.Time
		}

	case config.Count:
		r.Value = number(float64(measure.Count(history, m.State, period)))

	case config.Transition:
		trips := measure.Trips(history, m.From, m.To, m.Limit, period)
		r.Value = number(float64(len(trips)))

		if len(trips) > 0 {
			var total time.Duration
			for _, trip := range trips {
				total += trip
			}
			r.Average = number(total.Seconds() / float64(len(trips)))
			r.Longest = number(slices.Max(trips).Seconds())
		}
	}
}

func (r *Result) fromReadings(m config.Measurement, readings measure.Readings, period measure.Period) {
	switch m.Type {
	case config.Usage:
		r.Value = number(measure.Increase(readings, period))

	case config.Min:
		r.setExtreme(measure.Min(readings, period))

	case config.Max:
		r.setExtreme(measure.Max(readings, period))

	case config.Average:
		if average, found := measure.Average(readings, period); found {
			r.Value = number(average)
		}

	case config.Energy:
		if energy, found := measure.Energy(readings, period); found {
			r.Value = number(energy)
		}
	}
}

func (r *Result) setExtreme(sample measure.Sample[float64], found bool) {
	if found {
		r.Value, r.At = number(sample.Value), &sample.Time
	}
}

func number(value float64) *float64 { return &value }
