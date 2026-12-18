package influx

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Miklakapi/yore/internal/config"
	"github.com/Miklakapi/yore/internal/measure"
)

var computer = config.Measurement{Entity: "sensor.computer"}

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

	history, err := client.States(t.Context(), computer, period)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 || history[0].Value != "online" || history[1].Value != "offline" {
		t.Errorf("history = %v", history)
	}
}

func TestReadingsOfASourceAreSummed(t *testing.T) {
	var queries []string
	client := serve(t, func(w http.ResponseWriter, r *http.Request) {
		var request struct{ Query string }
		json.NewDecoder(r.Body).Decode(&request)
		queries = append(queries, request.Query)
		io.WriteString(w, ",result,table,_time,_value\r\n,_result,0,2026-12-02T12:00:00Z,7\r\n\r\n")
	})

	source := config.Source{Bucket: "dredge", Measurement: "vulnerabilities", Field: "urgent", Tags: map[string]string{"app": "slate"}}
	readings, err := client.Readings(t.Context(), config.Measurement{Source: &source}, period)
	if err != nil {
		t.Fatal(err)
	}
	if len(readings) != 2 || readings[0].Value != 7 {
		t.Errorf("readings = %v", readings)
	}

	for _, want := range []string{`from(bucket: "dredge")`, `r._field == "urgent" and r["app"] == "slate"`, "sum()"} {
		if !strings.Contains(queries[0], want) {
			t.Errorf("query %q lacks %q", queries[0], want)
		}
	}
}

func TestNoData(t *testing.T) {
	client := serve(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "\r\n")
	})

	history, err := client.States(t.Context(), computer, period)
	if err != nil || len(history) != 0 {
		t.Errorf("States() = %v, %v", history, err)
	}
}

func TestAFailedQueryIsAnError(t *testing.T) {
	client := serve(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unauthorized access", http.StatusUnauthorized)
	})

	if _, err := client.States(t.Context(), computer, period); err == nil {
		t.Error("an error response was accepted")
	}
}
