package influx

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Miklakapi/yore/internal/measure"
)

// States returns the states of the entity in the period, with the last one before it.
func (c *Client) States(ctx context.Context, entity string, period measure.Period) (measure.History, error) {
	// The last sample of every series first, so InfluxDB does not have to sort the whole past.
	before, err := c.query(ctx, c.states(entity, time.Unix(0, 0), period.Start, `
  |> last()
  |> keep(columns: ["_time", "_value"])
  |> group()
  |> sort(columns: ["_time"])
  |> tail(n: 1)`))
	if err != nil {
		return nil, err
	}

	within, err := c.query(ctx, c.states(entity, period.Start, period.End, `
  |> keep(columns: ["_time", "_value"])
  |> group()
  |> sort(columns: ["_time"])`))
	if err != nil {
		return nil, err
	}

	var history measure.History
	for _, row := range append(before, within...) {
		history = append(history, measure.Sample[string]{Time: row.time, Value: row.value})
	}

	return history, nil
}

// Home Assistant writes sensor.computer with the tags domain=sensor and entity_id=computer.
func (c *Client) states(entity string, start, stop time.Time, tail string) string {
	domain, id, _ := strings.Cut(entity, ".")

	return fmt.Sprintf(`from(bucket: %q)
  |> range(start: %s, stop: %s)
  |> filter(fn: (r) => r.domain == %q and r.entity_id == %q and r._field == "state")`,
		c.config.Bucket, start.UTC().Format(time.RFC3339), stop.UTC().Format(time.RFC3339), domain, id) + tail
}
