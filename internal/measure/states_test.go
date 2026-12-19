package measure

import (
	"slices"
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

func TestCount(t *testing.T) {
	history := History{{at(-5), "off"}, {at(1), "on"}, {at(2), "on"}, {at(3), "off"}, {at(4), "on"}}

	if got := Count(history, "on", day); got != 2 {
		t.Errorf("Count() = %d, want 2", got)
	}
}

func TestTrips(t *testing.T) {
	tests := []struct {
		name    string
		history History
		want    []time.Duration
	}{
		{"one trip", History{{at(1), "home"}, {at(7), "not_home"}, {at(8), "work"}}, []time.Duration{time.Hour}},
		{"repeated state", History{{at(1), "home"}, {at(6), "not_home"}, {at(7), "not_home"}, {at(8), "work"}}, []time.Duration{2 * time.Hour}},
		{"through another place", History{{at(1), "home"}, {at(7), "not_home"}, {at(8), "shop"}, {at(9), "not_home"}, {at(10), "work"}}, nil},
		{"went back", History{{at(1), "home"}, {at(2), "not_home"}, {at(3), "home"}, {at(7), "not_home"}, {at(8), "work"}}, []time.Duration{time.Hour}},
		{"over the limit", History{{at(1), "home"}, {at(2), "not_home"}, {at(9), "work"}}, nil},
		{"wrong direction", History{{at(1), "work"}, {at(2), "not_home"}, {at(3), "home"}}, nil},
	}

	for _, test := range tests {
		if got := Trips(test.history, "home", "work", 2*time.Hour, day); !slices.Equal(got, test.want) {
			t.Errorf("%s: got %v, want %v", test.name, got, test.want)
		}
	}
}

func TestAnyOfCountsAnOverlapOnce(t *testing.T) {
	computer := History{{at(-2), "online"}, {at(3), "offline"}, {at(8), "online"}, {at(9), "offline"}}
	lamp := History{{at(1), "on"}, {at(5), "off"}}

	merged := AnyOf([]Watched{{computer, "online"}, {lamp, "on"}})

	if got := TimeInState(merged, Met, day); got != 6*time.Hour {
		t.Errorf("got %v, want 6h", got)
	}
}

func TestLongestSession(t *testing.T) {
	history := History{{at(1), "on"}, {at(4), "off"}, {at(5), "on"}, {at(7), "off"}, {at(10), "on"}, {at(14), "off"}}

	tests := []struct {
		gap    time.Duration
		start  time.Time
		length time.Duration
	}{
		{0, at(10), 4 * time.Hour},
		{time.Hour, at(1), 6 * time.Hour},
	}

	for _, test := range tests {
		longest, found := LongestSession(history, "on", test.gap, day)
		if !found || !longest.Time.Equal(test.start) || longest.Value != test.length {
			t.Errorf("gap %v: got %+v", test.gap, longest)
		}
	}

	if _, found := LongestSession(history, "idle", 0, day); found {
		t.Error("found a session of a state that did not occur")
	}
}
