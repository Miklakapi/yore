package measure

import "time"

// TimeInState adds up how long the state lasted within the period.
// A state lasts until the next sample.
func TimeInState(history History, state string, period Period) time.Duration {
	var total time.Duration

	for i, sample := range history {
		end := period.End
		if i+1 < len(history) {
			end = history[i+1].Time
		}

		if sample.State == state {
			total += max(0, end.Sub(later(sample.Time, period.Start)))
		}
	}

	return total
}
