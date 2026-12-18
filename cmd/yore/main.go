package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/Miklakapi/lokislog"
	"github.com/Miklakapi/yore/internal/cli"
	"github.com/Miklakapi/yore/internal/config"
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

	if _, err := config.Load(flags.ConfigPath); err != nil {
		slog.Error("startup failed", "error", err)
		return exitError
	}

	slog.Info("started", "version", version.VersionString())

	return 0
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
