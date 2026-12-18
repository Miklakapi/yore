package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // TZ has to work in an image without the time zone files.

	"github.com/Miklakapi/lokislog"
	"github.com/Miklakapi/yore/internal/cli"
	"github.com/Miklakapi/yore/internal/config"
	"github.com/Miklakapi/yore/internal/influx"
	"github.com/Miklakapi/yore/internal/report"
	"github.com/Miklakapi/yore/internal/version"
)

const (
	exitError = 1
	exitUsage = 2
)

func main() {
	flags, err := cli.ParseFlags()
	if err != nil {
		printErrorAndExit(err, exitUsage)
	}

	if flags.Version {
		fmt.Println(version.VersionString())
		return
	}

	os.Exit(start(flags))
}

// start runs the app and returns the exit code.
func start(flags cli.CLI) int {
	closeLogging := setupLogging(flags.ConfigPath)
	defer closeLogging()

	cfg, err := config.Load(flags.ConfigPath)
	if err != nil {
		slog.Error("startup failed", "error", err)
		return exitError
	}

	if err := run(cfg); err != nil {
		slog.Error("run failed", "error", err)
		return exitError
	}

	return 0
}

func run(cfg config.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	reporter, err := newReporter(cfg)
	if err != nil {
		return err
	}

	slog.Info("started", "version", version.VersionString())

	reporter.Run(ctx)

	return nil
}

func newReporter(cfg config.Config) (report.Reporter, error) {
	if len(cfg.Measurements) == 0 {
		return report.Reporter{}, errors.New("no measurements in the config")
	}

	token := os.Getenv("YORE_INFLUXDB_TOKEN")
	if token == "" {
		return report.Reporter{}, errors.New("YORE_INFLUXDB_TOKEN is not set")
	}

	if err := os.MkdirAll(cfg.Data, 0o700); err != nil {
		return report.Reporter{}, err
	}

	at, err := time.Parse("15:04", cfg.Schedule)
	if err != nil {
		return report.Reporter{}, err
	}

	return report.Reporter{
		Data:         influx.New(*cfg.InfluxDB, token),
		Archive:      report.Archive{Dir: cfg.Data},
		Measurements: cfg.Measurements,
		Hour:         at.Hour(),
		Minute:       at.Minute(),
	}, nil
}

// The returned function sends the logs that still wait for Loki.
func setupLogging(configPath string) (closeLogging func()) {
	handlers := []slog.Handler{slog.NewTextHandler(os.Stderr, nil)}
	closeLogging = func() {}

	var lokiErr error
	if log := config.Log(configPath); log.Loki != nil {
		var level slog.Level
		_ = level.UnmarshalText([]byte(log.Level)) // Log returns only known levels.

		loki, err := lokislog.New(*log.Loki, "yore", level)
		if err == nil {
			handlers = append(handlers, loki)
			closeLogging = loki.Close
		}
		lokiErr = err
	}

	slog.SetDefault(slog.New(slog.NewMultiHandler(handlers...)))

	if lokiErr != nil {
		slog.Error("logs are not sent to Loki", "error", lokiErr)
	}

	return closeLogging
}

func printErrorAndExit(err error, code int) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(code)
}
