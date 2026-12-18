package store

import (
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/Miklakapi/yore/internal/report"
)

func open(t *testing.T) Store {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "yore.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestReports(t *testing.T) {
	db := open(t)

	if _, err := db.Report("2026-12"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Report() of nothing = %v", err)
	}

	for _, name := range []string{"old", "new"} {
		if err := db.SaveReport(report.Report{Month: "2026-12", Results: []report.Result{{Name: name}}}); err != nil {
			t.Fatal(err)
		}
	}

	found, err := db.Report("2026-12")
	if err != nil || found.Results[0].Name != "new" {
		t.Errorf("Report() = %+v, %v", found, err)
	}
}

func TestMonths(t *testing.T) {
	db := open(t)

	for _, month := range []string{"2026-12", "2025-01", "2026-02"} {
		if err := db.SaveReport(report.Report{Month: month}); err != nil {
			t.Fatal(err)
		}
	}

	months, err := db.Months(2026)
	if err != nil || !slices.Equal(months, []string{"2026-02", "2026-12"}) {
		t.Errorf("Months() = %v, %v", months, err)
	}
}

func TestThePasswordIsSetOnce(t *testing.T) {
	db := open(t)

	if err := db.SetUpPassword([]byte("first")); err != nil {
		t.Fatal(err)
	}
	if err := db.SetUpPassword([]byte("second")); !errors.Is(err, ErrPasswordSet) {
		t.Errorf("second SetUpPassword() = %v", err)
	}
	if err := db.ResetPassword(); err != nil {
		t.Fatal(err)
	}
	if hash, err := db.PasswordHash(); err != nil || len(hash) != 0 {
		t.Errorf("after a reset: %q, %v", hash, err)
	}
}

func TestATokenWorksOnce(t *testing.T) {
	db := open(t)
	now := time.Now()

	if err := db.AddToken("id", now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}
	for _, want := range []bool{true, false} {
		if ok, err := db.TakeToken("id"); err != nil || ok != want {
			t.Errorf("TakeToken() = %v, %v, want %v", ok, err, want)
		}
	}
}
