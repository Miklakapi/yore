package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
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

// Months returns the months of the year that have a report, in order.
func (s Store) Months(year int) ([]string, error) {
	rows, err := s.db.Query(`SELECT month FROM reports WHERE month LIKE ? ORDER BY month`, fmt.Sprintf("%04d-%%", year))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	months := []string{} // The page expects a list, also an empty one.
	for rows.Next() {
		var month string
		if err := rows.Scan(&month); err != nil {
			return nil, err
		}
		months = append(months, month)
	}

	return months, rows.Err()
}
