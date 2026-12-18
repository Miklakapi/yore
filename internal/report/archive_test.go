package report

import (
	"errors"
	"io/fs"
	"os"
	"testing"
)

func TestArchive(t *testing.T) {
	archive := Archive{Dir: t.TempDir()}

	if _, err := archive.Load("2026-12"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Load() of nothing = %v", err)
	}

	for _, value := range []float64{1, 2} {
		if err := archive.Save(Report{Month: "2026-12", Results: []Result{{Name: "A", Value: number(value)}}}); err != nil {
			t.Fatal(err)
		}
	}

	report, err := archive.Load("2026-12")
	if err != nil || *report.Results[0].Value != 2 {
		t.Errorf("Load() = %+v, %v", report, err)
	}

	if files, _ := os.ReadDir(archive.Dir); len(files) != 1 {
		t.Errorf("files = %v", files)
	}
}
