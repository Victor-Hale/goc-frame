package logs

import (
	"context"
)

type Logger interface {
	Debug(args ...interface{})
	Debugf(format string, args ...interface{})
	Info(args ...interface{})
	Infof(format string, args ...interface{})
	Warn(args ...interface{})
	Warnf(format string, args ...interface{})
	Error(args ...interface{})
	Errorf(format string, args ...interface{})
	Fatal(args ...interface{})
	Fatalf(format string, args ...interface{})
	Panic(args ...interface{})
	Panicf(format string, args ...interface{})
	WithField(key string, value interface{}) Logger
	WithFields(fields map[string]interface{}) Logger
	WithContext(ctx context.Context) Logger
}

var globalLogger Logger

// SetGlobalLogger @Description:set global logger
// @param logger
func SetGlobalLogger(logger Logger) {
	globalLogger = logger
}

// Global @Description: get global logger -> convenient ways
// @return Logger
func Global() Logger {
	if globalLogger == nil {
		panic("logger not initialized, call SetGlobalLogger first")
	}
	return globalLogger
}

func Debug(args ...interface{}) {
	Global().Debug(args...)
}

func Debugf(format string, args ...interface{}) {
	Global().Debugf(format, args...)
}

func Info(args ...interface{}) {
	Global().Info(args...)
}

func Infof(format string, args ...interface{}) {
	Global().Infof(format, args...)
}

func Warn(args ...interface{}) {
	Global().Warn(args...)
}

func Warnf(format string, args ...interface{}) {
	Global().Warnf(format, args...)
}

func Error(args ...interface{}) {
	Global().Error(args...)
}

func Errorf(format string, args ...interface{}) {
	Global().Errorf(format, args...)
}

func Fatal(args ...interface{}) {
	Global().Fatal(args...)
}

func Fatalf(format string, args ...interface{}) {
	Global().Fatalf(format, args...)
}

func Panic(args ...interface{}) {
	Global().Panic(args...)
}

func Panicf(format string, args ...interface{}) {
	Global().Panicf(format, args...)
}

func WithField(key string, value interface{}) Logger {
	return Global().WithField(key, value)
}

func WithFields(fields map[string]interface{}) Logger {
	return Global().WithFields(fields)
}

func WithContext(ctx context.Context) Logger {
	return Global().WithContext(ctx)
}
