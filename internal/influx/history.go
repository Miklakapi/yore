package influx

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Miklakapi/yore/internal/config"
	"github.com/Miklakapi/yore/internal/measure"
)

// States returns the states of the measurement in the period, with the last one before it.
func (c *Client) States(ctx context.Context, m config.Measurement, period measure.Period) (measure.History, error) {
	asText := func(value string) (string, error) { return value, nil }

	return read(ctx, c, c.selection(m, "state"), period, asText)
}

// Readings returns the numbers of the measurement in the period, with the last one before it.
func (c *Client) Readings(ctx context.Context, m config.Measurement, period measure.Period) (measure.Readings, error) {
	selection := c.selection(m, "value")

	selection.shape = `
  |> toFloat()`
	if m.Source != nil {
		selection.shape += `
  |> group(columns: ["_time"])
  |> sum()`
	}

	asNumber := func(value string) (float64, error) { return strconv.ParseFloat(value, 64) }

	return read(ctx, c, selection, period, asNumber)
}

// selection is what to read from InfluxDB.
type selection struct {
	bucket, filter string
	shape          string // Steps applied to the values before they are put in order.
}

// Home Assistant writes sensor.computer with the tags domain=sensor and entity_id=computer,
// a state in the field "state" and a number in the field "value".
func (c *Client) selection(m config.Measurement, entityField string) selection {
	if m.Source == nil {
		domain, id, _ := strings.Cut(m.Entity, ".")

		return selection{
			bucket: c.config.Bucket,
			filter: fmt.Sprintf(`r.domain == %q and r.entity_id == %q and r._field == %q`, domain, id, entityField),
		}
	}

	filter := fmt.Sprintf(`r._measurement == %q and r._field == %q`, m.Source.Measurement, m.Source.Field)
	for _, tag := range slices.Sorted(maps.Keys(m.Source.Tags)) {
		filter += fmt.Sprintf(` and r[%q] == %q`, tag, m.Source.Tags[tag])
	}

	return selection{bucket: cmp.Or(m.Source.Bucket, c.config.Bucket), filter: filter}
}

// flux reads a range of time. The pick narrows every series down before they are joined.
func (s selection) flux(start, stop time.Time, pick string) string {
	return fmt.Sprintf(`from(bucket: %q)
  |> range(start: %s, stop: %s)
  |> filter(fn: (r) => %s)%s
  |> keep(columns: ["_time", "_value"])%s
  |> group()
  |> sort(columns: ["_time"])`,
		s.bucket, start.UTC().Format(time.RFC3339), stop.UTC().Format(time.RFC3339), s.filter, pick, s.shape)
}

func read[T any](ctx context.Context, c *Client, s selection, period measure.Period,
	parse func(string) (T, error)) (measure.Series[T], error) {

	// The last sample of every series first, so InfluxDB does not have to sort the whole past.
	before, err := c.query(ctx, s.flux(time.Unix(0, 0), period.Start, `
  |> last()`)+`
  |> tail(n: 1)`)
	if err != nil {
		return nil, err
	}

	within, err := c.query(ctx, s.flux(period.Start, period.End, ""))
	if err != nil {
		return nil, err
	}

	var series measure.Series[T]
	for _, row := range append(before, within...) {
		value, err := parse(row.value)
		if err != nil {
			return nil, fmt.Errorf("influxdb: %w", err)
		}
		series = append(series, measure.Sample[T]{Time: row.time, Value: value})
	}

	return series, nil
}
