package web

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/Miklakapi/yore/internal/measure"
	"github.com/Miklakapi/yore/internal/report"
	"github.com/Miklakapi/yore/internal/store"
)

type reports struct {
	store    store.Store
	reporter report.Reporter
}

// shown is a report with the one before it, to compare with.
type shown struct {
	Report   report.Report  `json:"report"`
	Previous *report.Report `json:"previous"`
	Preview  bool           `json:"preview"` // The month is not over, nothing is saved.
}

// year lists the months of the year that have a report.
func (rs reports) year(w http.ResponseWriter, r *http.Request) {
	year, err := strconv.Atoi(r.PathValue("year"))
	if err != nil {
		http.Error(w, "invalid year", http.StatusBadRequest)
		return
	}

	months, err := rs.store.Months(year)
	if err != nil {
		fail(w, "reports not listed", err)
		return
	}

	answer(w, http.StatusOK, map[string][]string{"months": months})
}

func (rs reports) month(w http.ResponseWriter, r *http.Request) {
	period, ok := givenMonth(w, r)
	if !ok {
		return
	}

	found, preview, err := rs.reporter.View(r.Context(), period, time.Now())
	if err != nil {
		refuse(w, err)
		return
	}

	rs.show(w, period, shown{Report: found, Preview: preview})
}

// regenerate answers with the lost measurements when it needs ?force to go on.
func (rs reports) regenerate(w http.ResponseWriter, r *http.Request) {
	period, ok := givenMonth(w, r)
	if !ok {
		return
	}

	created, err := rs.reporter.Regenerate(r.Context(), period, time.Now(), r.URL.Query().Has("force"))
	if err != nil {
		refuse(w, err)
		return
	}

	rs.show(w, period, shown{Report: created})
}

func (rs reports) show(w http.ResponseWriter, period measure.Period, s shown) {
	before := period.Start.AddDate(0, -1, 0).Format("2006-01")

	previous, err := rs.store.Report(before)
	switch {
	case err == nil:
		s.Previous = &previous
	case !errors.Is(err, fs.ErrNotExist):
		fail(w, "report not read", err)
		return
	}

	answer(w, http.StatusOK, s)
}

func givenMonth(w http.ResponseWriter, r *http.Request) (measure.Period, bool) {
	month, err := time.ParseInLocation("2006-01", r.PathValue("month"), time.Local)
	if err != nil {
		http.Error(w, "invalid month", http.StatusBadRequest)
		return measure.Period{}, false
	}

	return report.Month(month.Year(), month.Month(), time.Local), true
}

func refuse(w http.ResponseWriter, err error) {
	var lost report.LostError

	switch {
	case errors.As(err, &lost):
		answer(w, http.StatusConflict, map[string][]string{"lost": lost.Names})
	case errors.Is(err, report.ErrNoData), errors.Is(err, report.ErrFuture):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, report.ErrNotOver):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		fail(w, "report not created", err)
	}
}

func answer(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

func fail(w http.ResponseWriter, message string, err error) {
	slog.Error(message, "error", err)
	http.Error(w, message, http.StatusInternalServerError)
}
