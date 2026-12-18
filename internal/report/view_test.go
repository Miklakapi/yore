package report

import (
	"errors"
	"slices"
	"testing"

	"github.com/Miklakapi/yore/internal/measure"
)

var someData = fake{readings: map[string]measure.Readings{"sensor.a": {{Time: day(1), Value: 1}}}}

func TestView(t *testing.T) {
	r := reporter(t, someData)

	_, preview, err := r.View(t.Context(), december, day(10))
	if err != nil || !preview {
		t.Errorf("a month in progress: preview = %v, %v", preview, err)
	}
	if _, err := r.Archive.Report("2026-12"); err == nil {
		t.Error("the preview was saved")
	}

	if _, _, err := r.View(t.Context(), december, day(-5)); !errors.Is(err, ErrFuture) {
		t.Errorf("a month to come: %v", err)
	}

	if _, preview, err := r.View(t.Context(), december, day(40)); err != nil || preview {
		t.Fatalf("a month that is over: preview = %v, %v", preview, err)
	}
	r.Data = fake{err: errors.New("down")}
	if _, _, err := r.View(t.Context(), december, day(40)); err != nil {
		t.Errorf("a saved report needs no data: %v", err)
	}
}

func TestRegenerateKeepsWhatWouldBeLost(t *testing.T) {
	r := reporter(t, someData)
	r.Archive.SaveReport(Report{Month: "2026-12", Results: []Result{{Name: "A", Value: number(5)}, {Name: "Gone", Value: number(1)}}})

	_, err := r.Regenerate(t.Context(), december, day(40), false)

	var lost LostError
	if !errors.As(err, &lost) || !slices.Equal(lost.Names, []string{"Gone"}) {
		t.Errorf("Regenerate() = %v", err)
	}
	if old, _ := r.Archive.Report("2026-12"); len(old.Results) != 2 {
		t.Errorf("the old report was replaced: %+v", old)
	}

	if _, err := r.Regenerate(t.Context(), december, day(40), true); err != nil {
		t.Fatal(err)
	}
	if replaced, _ := r.Archive.Report("2026-12"); len(replaced.Results) != 1 {
		t.Errorf("the report was not replaced: %+v", replaced)
	}
}
