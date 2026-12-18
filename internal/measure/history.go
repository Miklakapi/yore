// Package measure turns the history of an entity into the numbers of a report.
package measure

import "time"

// Period runs from Start up to, but without, End.
type Period struct {
	Start, End time.Time
}

type Sample struct {
	Time  time.Time
	State string
}

// History is ordered by time. It may begin with the last sample before the period,
// which tells the state the period started in.
type History []Sample

// Since returns when the history starts to cover the period.
// It returns false when it does not cover it at all.
func (h History) Since(period Period) (time.Time, bool) {
	if len(h) == 0 || !h[0].Time.Before(period.End) {
		return time.Time{}, false
	}

	return later(h[0].Time, period.Start), true
}

func later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}

	return b
}
