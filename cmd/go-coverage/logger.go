package main

import (
	"fmt"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"golang.org/x/term"
)

func newLogger(debug bool, format string, noColor bool) (*zap.Logger, error) {
	level := zap.InfoLevel
	if debug {
		level = zap.DebugLevel
	}

	encoder, err := buildEncoder(format, noColor)
	if err != nil {
		return nil, err
	}

	core := zapcore.NewCore(encoder, zapcore.Lock(os.Stderr), level)

	return zap.New(core), nil
}

func buildEncoder(format string, noColor bool) (zapcore.Encoder, error) {
	if format == "auto" {
		if term.IsTerminal(int(os.Stderr.Fd())) { //nolint:gosec // fd fits in int
			format = "console"
		} else {
			format = "json"
		}
	}

	switch format {
	case "console":
		cfg := zap.NewDevelopmentEncoderConfig()
		if noColor || os.Getenv("NO_COLOR") != "" {
			cfg.EncodeLevel = zapcore.CapitalLevelEncoder
		} else {
			cfg.EncodeLevel = zapcore.CapitalColorLevelEncoder
		}

		return zapcore.NewConsoleEncoder(cfg), nil
	case "json":
		return zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), nil
	default:
		return nil, fmt.Errorf("unknown log format: %q (valid: auto, console, json)", format)
	}
}
