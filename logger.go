package main

import (
	"go.uber.org/zap"
)

type logger struct {
	logger *zap.Logger
}

// Info logs an info message.
func (l *logger) Info(message string, args ...any) {
	l.logger.Info(message, zap.Any("Args: ", args))
}

// Error logs an error message.
func (l *logger) Error(message string, args ...any) {
	l.logger.Error(message, zap.Any("Args: ", args))
}

// newLogger creates a new logger instance.
func newLogger() *logger {
	l, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}
	return &logger{logger: l}
}
