package main

import (
	"go.uber.org/zap"
)

type logger struct {
	logger *zap.Logger
}

func (l *logger) info(message string, args ...any) {
	l.logger.Info(message, zap.Any("Args: ", args))
}

func (l *logger) error(message string, args ...any) {
	l.logger.Error(message, zap.Any("Args: ", args))
}

func newLogger() *logger {
	l, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}
	return &logger{logger: l}
}
