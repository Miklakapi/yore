package report

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const monthFormat = "2006-01"

// Archive keeps one JSON file for every month in a directory.
type Archive struct {
	Dir string
}

// Load returns an error matching fs.ErrNotExist when the month has no report.
func (a Archive) Load(month string) (Report, error) {
	var report Report

	data, err := os.ReadFile(a.path(month))
	if err != nil {
		return report, err
	}

	return report, json.Unmarshal(data, &report)
}

// Save replaces the report of the month. The old one stays until the new one is complete.
func (a Archive) Save(report Report) error {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}

	file, err := os.CreateTemp(a.Dir, "*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name()) // Nothing to remove once it is renamed.
	defer file.Close()

	if _, err := file.Write(data); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}

	return os.Rename(file.Name(), a.path(report.Month))
}

func (a Archive) path(month string) string {
	return filepath.Join(a.Dir, month+".json")
}
