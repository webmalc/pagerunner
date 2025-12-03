package main

import (
	"go.uber.org/zap"
)

type logger struct {
	logger *zap.Logger
}

// info logs an info message.
func (l *logger) info(message string, args ...any) {
	l.logger.Info(message, zap.Any("Args: ", args))
}

// error logs an error message.
func (l *logger) error(message string, args ...any) {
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
