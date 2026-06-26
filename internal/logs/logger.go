package logs

import (
	"sync"

	"github.com/sirupsen/logrus"
)

type Logger interface {
	Info(args ...interface{})
	Infof(format string, args ...interface{})
	Error(args ...interface{})
	Errorf(format string, args ...interface{})
}

type defaultLogger struct {
	logger *logrus.Logger
}

var (
	instance Logger
	once     sync.Once
)

func NewLogger() Logger {
	l := logrus.New()
	l.SetFormatter(&logrus.JSONFormatter{})
	l.SetLevel(logrus.InfoLevel)
	return &defaultLogger{logger: l}
}

// GetLogger returns the singleton logger instance.
func GetLogger() Logger {
	once.Do(func() {
		instance = NewLogger()
	})
	return instance
}

func (l *defaultLogger) Info(args ...interface{}) {
	l.logger.Info(args...)
}

func (l *defaultLogger) Infof(format string, args ...interface{}) {
	l.logger.Infof(format, args...)
}

func (l *defaultLogger) Error(args ...interface{}) {
	l.logger.Error(args...)
}

func (l *defaultLogger) Errorf(format string, args ...interface{}) {
	l.logger.Errorf(format, args...)
}
