package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap/zapcore"
)

func TestNewLogger_ConsoleFormat(t *testing.T) {
	t.Parallel()

	log, err := newLogger(false, "console", false)
	assert.NoError(t, err)
	assert.NotNil(t, log)

	// Should log at info level
	log.Info("test message")
}

func TestNewLogger_JSONFormat(t *testing.T) {
	t.Parallel()

	log, err := newLogger(false, "json", false)
	assert.NoError(t, err)
	assert.NotNil(t, log)

	log.Info("test message")
}

func TestNewLogger_DebugLevel(t *testing.T) {
	t.Parallel()

	log, err := newLogger(true, "console", false)
	assert.NoError(t, err)
	assert.NotNil(t, log)

	// Debug messages should be enabled
	ce := log.Check(zapcore.DebugLevel, "debug msg")
	assert.NotNil(t, ce)
}

func TestNewLogger_InfoLevel(t *testing.T) {
	t.Parallel()

	log, err := newLogger(false, "console", false)
	assert.NoError(t, err)
	assert.NotNil(t, log)

	// Debug messages should NOT be enabled
	ce := log.Check(zapcore.DebugLevel, "debug msg")
	assert.Nil(t, ce)
}

func TestNewLogger_AutoFormat_FallsBackToJSON(t *testing.T) {
	t.Parallel()

	// In test environment stderr is not a terminal → should produce JSON encoder
	log, err := newLogger(false, "auto", false)
	assert.NoError(t, err)
	assert.NotNil(t, log)
}

func TestNewLogger_NoColorEnv(t *testing.T) {
	t.Setenv("NO_COLOR", "1")

	log, err := newLogger(false, "console", false)
	assert.NoError(t, err)
	assert.NotNil(t, log)
}

func TestNewLogger_InvalidFormat(t *testing.T) {
	t.Parallel()

	_, err := newLogger(false, "invalid", false)
	assert.Error(t, err)
}
