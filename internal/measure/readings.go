package measure

import "time"

// Increase tells how much a counter grew within the period.
// A drop means the counter started over, so it adds nothing.
// Zeros are skipped: a counter that glitches to zero would otherwise add its whole value again.
func Increase(readings Readings, period Period) float64 {
	total, previous := 0.0, 0.0

	for _, reading := range readings {
		if reading.Value <= 0 {
			continue
		}

		if previous > 0 && period.contains(reading.Time) {
			total += max(0, reading.Value-previous)
		}
		previous = reading.Value
	}

	return total
}

// Min returns the lowest value of the period and when it was first reached.
// It returns false when there is no data.
func Min(readings Readings, period Period) (Sample[float64], bool) {
	return extreme(readings, period, func(a, b float64) bool { return a < b })
}

func Max(readings Readings, period Period) (Sample[float64], bool) {
	return extreme(readings, period, func(a, b float64) bool { return a > b })
}

func extreme(readings Readings, period Period, beats func(a, b float64) bool) (best Sample[float64], found bool) {
	for span := range readings.spans(period) {
		if !found || beats(span.value, best.Value) {
			best, found = Sample[float64]{Time: span.start, Value: span.value}, true
		}
	}

	return best, found
}

// Average weighs every value by how long it lasted.
func Average(readings Readings, period Period) (float64, bool) {
	sum, length := integral(readings, period)
	if length == 0 {
		return 0, false
	}

	return sum / length.Seconds(), true
}

// Energy returns the kWh of readings in watts.
func Energy(readings Readings, period Period) (float64, bool) {
	wattSeconds, length := integral(readings, period)

	return wattSeconds / 3_600_000, length > 0
}

// integral adds up every value times the seconds it lasted, and how long they all lasted.
func integral(readings Readings, period Period) (sum float64, length time.Duration) {
	for span := range readings.spans(period) {
		sum += span.value * span.length.Seconds()
		length += span.length
	}

	return sum, length
}
