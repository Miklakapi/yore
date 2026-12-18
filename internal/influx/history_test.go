package influx

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Miklakapi/yore/internal/config"
	"github.com/Miklakapi/yore/internal/measure"
)

var period = measure.Period{
	Start: time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC),
	End:   time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC),
}

func serve(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return New(config.InfluxDB{URL: server.URL, Org: "home", Bucket: "data"}, "secret")
}

func TestStates(t *testing.T) {
	client := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Token secret" || r.URL.Query().Get("org") != "home" {
			t.Errorf("request = %v %v", r.URL, r.Header)
		}

		query, _ := io.ReadAll(r.Body)
		row := ",_result,0,2026-12-02T08:00:00.5Z,offline"
		if strings.Contains(string(query), "tail(n: 1)") {
			row = ",_result,0,2026-11-30T23:00:00Z,online"
		}
		io.WriteString(w, ",result,table,_time,_value\r\n"+row+"\r\n\r\n")
	})

	history, err := client.States(t.Context(), "sensor.computer", period)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 || history[0].Value != "online" || history[1].Value != "offline" {
		t.Errorf("history = %v", history)
	}
}

func TestNoData(t *testing.T) {
	client := serve(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "\r\n")
	})

	history, err := client.States(t.Context(), "sensor.computer", period)
	if err != nil || len(history) != 0 {
		t.Errorf("States() = %v, %v", history, err)
	}
}

func TestAFailedQueryIsAnError(t *testing.T) {
	client := serve(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unauthorized access", http.StatusUnauthorized)
	})

	if _, err := client.States(t.Context(), "sensor.computer", period); err == nil {
		t.Error("an error response was accepted")
	}
}
