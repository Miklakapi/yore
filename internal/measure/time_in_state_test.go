package measure

import (
	"testing"
	"time"
)

func at(hour int) time.Time {
	return time.Date(2026, time.December, 1, hour, 0, 0, 0, time.UTC)
}

var day = Period{Start: at(0), End: at(24)}

func TestTimeInState(t *testing.T) {
	tests := []struct {
		name    string
		history History
		want    time.Duration
	}{
		{"no data", nil, 0},
		{"state from before the period", History{{at(-5), "on"}, {at(2), "off"}}, 2 * time.Hour},
		{"state lasts to the end", History{{at(20), "on"}}, 4 * time.Hour},
		{"repeated state", History{{at(1), "on"}, {at(2), "on"}, {at(3), "off"}}, 2 * time.Hour},
		{"other states", History{{at(1), "off"}}, 0},
	}

	for _, test := range tests {
		if got := TimeInState(test.history, "on", day); got != test.want {
			t.Errorf("%s: got %v, want %v", test.name, got, test.want)
		}
	}
}

func TestSince(t *testing.T) {
	tests := []struct {
		history History
		since   time.Time
		covered bool
	}{
		{nil, time.Time{}, false},
		{History{{at(-5), "on"}}, at(0), true},
		{History{{at(7), "on"}}, at(7), true},
		{History{{at(30), "on"}}, time.Time{}, false},
	}

	for _, test := range tests {
		since, covered := test.history.Since(day)
		if !since.Equal(test.since) || covered != test.covered {
			t.Errorf("Since(%v) = %v, %v", test.history, since, covered)
		}
	}
}
