package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"
	_ "time/tzdata" // TZ has to work in an image without the time zone files.

	"github.com/Miklakapi/lokislog"
	"github.com/Miklakapi/yore/internal/cli"
	"github.com/Miklakapi/yore/internal/config"
	"github.com/Miklakapi/yore/internal/influx"
	"github.com/Miklakapi/yore/internal/report"
	"github.com/Miklakapi/yore/internal/store"
	"github.com/Miklakapi/yore/internal/version"
	"github.com/Miklakapi/yore/internal/web"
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

	if flags.ResetPassword {
		if err := resetPassword(cfg); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitError
		}
		fmt.Println("There is no password now. Open Yore to set a new one.")
		return 0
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

	db, err := openStore(cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	reporter, err := newReporter(cfg, db)
	if err != nil {
		return err
	}

	handler, err := web.New(cfg, db, reporter)
	if err != nil {
		return err
	}

	var reporting sync.WaitGroup
	reporting.Go(func() { reporter.Run(ctx) })
	defer reporting.Wait()
	defer stop() // Also when the server fails, so the reporting ends.

	slog.Info("started", "version", version.VersionString(), "listen", cfg.Listen)

	return serve(ctx, cfg.Listen, handler)
}

// serve answers until the context ends, and lets the requests in progress finish.
func serve(ctx context.Context, address string, handler http.Handler) error {
	server := &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
	}

	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	deadline, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return server.Shutdown(deadline)
}

func resetPassword(cfg config.Config) error {
	db, err := openStore(cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	return db.ResetPassword()
}

func openStore(cfg config.Config) (store.Store, error) {
	if err := os.MkdirAll(filepath.Dir(cfg.Database), 0o700); err != nil {
		return store.Store{}, err
	}

	return store.Open(cfg.Database)
}

func newReporter(cfg config.Config, archive report.Archive) (report.Reporter, error) {
	if len(cfg.Measurements) == 0 {
		return report.Reporter{}, errors.New("no measurements in the config")
	}

	token := os.Getenv("YORE_INFLUXDB_TOKEN")
	if token == "" {
		return report.Reporter{}, errors.New("YORE_INFLUXDB_TOKEN is not set")
	}

	at, err := time.Parse("15:04", cfg.Schedule)
	if err != nil {
		return report.Reporter{}, err
	}

	return report.Reporter{
		Data:         influx.New(*cfg.InfluxDB, token),
		Archive:      archive,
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
