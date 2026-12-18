package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io/fs"

	"github.com/Miklakapi/yore/internal/report"
)

// Report returns an error matching fs.ErrNotExist when the month has none.
func (s Store) Report(month string) (report.Report, error) {
	var found report.Report
	var data []byte

	err := s.db.QueryRow(`SELECT data FROM reports WHERE month = ?`, month).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return found, fs.ErrNotExist
	}
	if err != nil {
		return found, err
	}

	return found, json.Unmarshal(data, &found)
}

// SaveReport replaces the report of the month.
func (s Store) SaveReport(r report.Report) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(`INSERT OR REPLACE INTO reports VALUES (?, ?)`, r.Month, data)

	return err
}
