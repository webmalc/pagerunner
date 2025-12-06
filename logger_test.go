package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func _runFunctionAndCaptureOutput(callbackFunc func()) string {
	oldStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	callbackFunc()

	w.Close()
	os.Stderr = oldStderr
	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	return output
}

func TestNewLogger(t *testing.T) {
	l := newLogger()
	assert.NotNil(t, l.logger)
}

func TestLoggerLog(t *testing.T) {
	output := _runFunctionAndCaptureOutput(func() {
		l := newLogger()
		l.Info("some unique message #290", []string{"foo", "bar"})
	})
	assert.Contains(t, output, "some unique message #290")
	assert.Contains(t, output, "foo")
	assert.Contains(t, output, "bar")
	assert.Contains(t, output, "info")
}

func TestLoggerError(t *testing.T) {
	output := _runFunctionAndCaptureOutput(func() {
		l := newLogger()
		l.Error("some unique message #234", []string{"foo", "bar"})
	})
	assert.Contains(t, output, "some unique message #234")
	assert.Contains(t, output, "foo")
	assert.Contains(t, output, "bar")
	assert.Contains(t, output, "error")
}
