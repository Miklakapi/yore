// Package measure turns the history of an entity into the numbers of a report.
package measure

import (
	"iter"
	"time"
)

// Period runs from Start up to, but without, End.
type Period struct {
	Start, End time.Time
}

func (p Period) contains(t time.Time) bool {
	return !t.Before(p.Start) && t.Before(p.End)
}

type Sample[T any] struct {
	Time  time.Time
	Value T
}

// Series is ordered by time, and a value lasts until the next sample.
// It may begin with the last sample before the period, which tells how the period started.
type Series[T any] []Sample[T]

type (
	History  = Series[string]  // States.
	Readings = Series[float64] // Numbers.
)

// Since returns when the series starts to cover the period.
// It returns false when it does not cover it at all.
func (s Series[T]) Since(period Period) (time.Time, bool) {
	if len(s) == 0 || !s[0].Time.Before(period.End) {
		return time.Time{}, false
	}

	return later(s[0].Time, period.Start), true
}

type span[T any] struct {
	value  T
	start  time.Time
	length time.Duration
}

// spans yields how long each value lasted within the period.
func (s Series[T]) spans(period Period) iter.Seq[span[T]] {
	return func(yield func(span[T]) bool) {
		for i, sample := range s {
			start, end := later(sample.Time, period.Start), period.End
			if i+1 < len(s) && s[i+1].Time.Before(end) {
				end = s[i+1].Time
			}

			if end.After(start) && !yield(span[T]{sample.Value, start, end.Sub(start)}) {
				return
			}
		}
	}
}

func later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}

	return b
}
