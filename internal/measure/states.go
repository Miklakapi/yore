package measure

import (
	"slices"
	"time"
)

// TimeInState adds up how long the state lasted within the period.
func TimeInState(history History, state string, period Period) time.Duration {
	var total time.Duration

	for span := range history.spans(period) {
		if span.value == state {
			total += span.length
		}
	}

	return total
}

// Count tells how many times the state was entered within the period.
func Count(history History, state string, period Period) int {
	changes, count := changes(history), 0

	for i := 1; i < len(changes); i++ {
		if changes[i].Value == state && period.contains(changes[i].Time) {
			count++
		}
	}

	return count
}

// onTheWay is the state of a person in Home Assistant who is in no zone.
const onTheWay = "not_home"

// Trips returns how long each way from one state straight to the other took,
// for the ones that ended within the period and took no longer than the limit.
// A stop in any other state on the way means it was not such a trip.
func Trips(history History, from, to string, limit time.Duration, period Period) []time.Duration {
	changes := changes(history)
	var trips []time.Duration

	for i := 2; i < len(changes); i++ {
		departure, arrival := changes[i-1], changes[i]
		if changes[i-2].Value != from || departure.Value != onTheWay || arrival.Value != to {
			continue
		}

		if took := arrival.Time.Sub(departure.Time); took <= limit && period.contains(arrival.Time) {
			trips = append(trips, took)
		}
	}

	return trips
}

// changes drops the samples that repeat the state before them.
func changes(history History) History {
	return slices.CompactFunc(slices.Clone(history), func(a, b Sample[string]) bool { return a.Value == b.Value })
}
