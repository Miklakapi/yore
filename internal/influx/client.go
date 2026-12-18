// Package influx reads what Home Assistant wrote to InfluxDB 2.
package influx

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/Miklakapi/yore/internal/config"
)

const timeout = time.Minute

type Client struct {
	config config.InfluxDB
	token  string
	http   *http.Client
}

func New(cfg config.InfluxDB, token string) *Client {
	return &Client{config: cfg, token: token, http: &http.Client{Timeout: timeout}}
}

// query runs a Flux script that yields the columns _time and _value.
func (c *Client) query(ctx context.Context, flux string) ([]row, error) {
	body, err := json.Marshal(map[string]any{
		"query":   flux,
		"dialect": map[string]any{"annotations": []string{}},
	})
	if err != nil {
		return nil, err
	}

	endpoint := strings.TrimRight(c.config.URL, "/") + "/api/v2/query?org=" + url.QueryEscape(c.config.Org)

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(string(body)))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Token "+c.token)
	request.Header.Set("Content-Type", "application/json")

	response, err := c.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("influxdb: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		message, _ := io.ReadAll(io.LimitReader(response.Body, 1024))
		return nil, fmt.Errorf("influxdb: %s: %s", response.Status, strings.TrimSpace(string(message)))
	}

	rows, err := parse(response.Body)
	if err != nil {
		return nil, fmt.Errorf("influxdb: %w", err)
	}

	return rows, nil
}

type row struct {
	time  time.Time
	value string
}

func parse(body io.Reader) ([]row, error) {
	records, err := csv.NewReader(body).ReadAll()
	if err != nil || len(records) == 0 {
		return nil, err
	}

	timeColumn := slices.Index(records[0], "_time")
	valueColumn := slices.Index(records[0], "_value")
	if timeColumn < 0 || valueColumn < 0 {
		return nil, fmt.Errorf("unexpected columns: %v", records[0])
	}

	rows := make([]row, 0, len(records)-1)
	for _, record := range records[1:] {
		at, err := time.Parse(time.RFC3339Nano, record[timeColumn])
		if err != nil {
			return nil, err
		}
		rows = append(rows, row{time: at, value: record[valueColumn]})
	}

	return rows, nil
}
