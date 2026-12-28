package measure

import "testing"

func TestIncrease(t *testing.T) {
	readings := Readings{{at(-5), 10}, {at(1), 12}, {at(2), 15}, {at(3), 0}, {at(4), 15}, {at(5), 1}, {at(6), 3}, {at(30), 50}}

	if got := Increase(readings, day); got != 7 {
		t.Errorf("Increase() = %v, want 7", got)
	}
}

func TestExtremesAndAverage(t *testing.T) {
	readings := Readings{{at(-9), -50}, {at(-5), 10}, {at(12), 30}, {at(18), 10}}

	lowest, _ := Min(readings, day)
	highest, _ := Max(readings, day)
	average, _ := Average(readings, day)

	if lowest.Value != 10 || !lowest.Time.Equal(at(0)) {
		t.Errorf("Min() = %v", lowest)
	}
	if highest.Value != 30 || !highest.Time.Equal(at(12)) {
		t.Errorf("Max() = %v", highest)
	}
	if average != 15 {
		t.Errorf("Average() = %v, want 15", average)
	}
}

func TestEnergy(t *testing.T) {
	// 100 W for 12 hours, then 200 W for 12 hours.
	readings := Readings{{at(-5), 100}, {at(12), 200}}

	if got, found := Energy(readings, day); !found || got != 3.6 {
		t.Errorf("Energy() = %v, %v", got, found)
	}
	if _, found := Energy(nil, day); found {
		t.Error("Energy() found a value")
	}
}

func TestNoReadings(t *testing.T) {
	if _, found := Min(nil, day); found {
		t.Error("Min() found a value")
	}
	if _, found := Average(nil, day); found {
		t.Error("Average() found a value")
	}
}
