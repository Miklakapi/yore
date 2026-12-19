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

// LongestSession returns how long the longest stay in the state was and when it began.
// A break no longer than the gap does not end a session, and is a part of its length.
// It returns false when the state did not occur.
func LongestSession(history History, state string, gap time.Duration, period Period) (longest Sample[time.Duration], found bool) {
	var start, end time.Time

	for span := range history.spans(period) {
		if span.value != state {
			continue
		}

		if end.IsZero() || span.start.Sub(end) > gap {
			start = span.start
		}
		end = span.start.Add(span.length)

		if length := end.Sub(start); length > longest.Value {
			longest, found = Sample[time.Duration]{Time: start, Value: length}, true
		}
	}

	return longest, found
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

// Met is the state of a history made by AnyOf while at least one condition holds.
const Met = "met"

// Watched is a history and the state looked for in it.
type Watched struct {
	History History
	State   string
}

// AnyOf merges histories into one, so that the time they overlap is there only once.
func AnyOf(watched []Watched) History {
	type change struct {
		Sample[string]
		source int
	}

	var all []change
	for source, w := range watched {
		for _, sample := range w.History {
			all = append(all, change{sample, source})
		}
	}
	slices.SortStableFunc(all, func(a, b change) int { return a.Time.Compare(b.Time) })

	holding := map[int]bool{}
	merged := make(History, 0, len(all))

	for _, c := range all {
		if c.Value == watched[c.source].State {
			holding[c.source] = true
		} else {
			delete(holding, c.source)
		}

		state := ""
		if len(holding) > 0 {
			state = Met
		}
		merged = append(merged, Sample[string]{Time: c.Time, Value: state})
	}

	return merged
}
