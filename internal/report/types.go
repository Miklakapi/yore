// Package report builds the report of a month and keeps it in a file.
package report

import (
	"time"

	"github.com/Miklakapi/yore/internal/config"
)

// Report is frozen once saved, so it holds everything needed to show it.
type Report struct {
	Month     string    `json:"month"` // 2026-12
	CreatedAt time.Time `json:"created_at"`
	Results   []Result  `json:"results"`
}

// Result is what one measurement came to. Times are in seconds.
type Result struct {
	Name string                 `json:"name"`
	Type config.MeasurementType `json:"type"`
	Unit string                 `json:"unit,omitempty"`

	Value *float64   `json:"value"`           // Null means there is no data.
	Since *time.Time `json:"since,omitempty"` // Set when the data starts later than the month.

	PerDay  *float64   `json:"per_day,omitempty"` // time_in_state.
	Average *float64   `json:"average,omitempty"` // transition: of one trip.
	Longest *float64   `json:"longest,omitempty"` // transition and time_in_state.
	At      *time.Time `json:"at,omitempty"`      // min, max, and the start of the longest session.
}

// Empty tells that no measurement has any data.
func (r Report) Empty() bool {
	for _, result := range r.Results {
		if result.Value != nil {
			return false
		}
	}

	return true
}
