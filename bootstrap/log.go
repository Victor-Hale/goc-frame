package bootstrap

import (
	"context"
	"goc/config"
	goclog "goc/logs"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

type LogrusLogger struct {
	logger *logrus.Logger
}

// InitLogger @Description:init log
// @param log
// @return error
func initLogger(log *config.Log) error {
	var err error
	logrusLogger := logrus.New()

	// Set the log level
	level, err := logrus.ParseLevel(log.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	logrusLogger.SetLevel(level)

	// Create log directory
	if log.Path != "" {
		dir := filepath.Dir(log.Path)
		if err = os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	// Set the output
	var writers []io.Writer

	if log.Path != "" {
		baseDir := filepath.Dir(log.Path)
		writers = append(writers, newDailyFileWriter(baseDir, log.MaxAge))
	}

	if log.AlsoStdout || len(writers) == 0 {
		writers = append(writers, os.Stdout)
	}

	logrusLogger.SetOutput(io.MultiWriter(writers...))

	// Set the format
	if log.JSONFormat {
		logrusLogger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
			CallerPrettyfier: func(f *runtime.Frame) (string, string) {
				// Simplify the file path
				filename := f.File
				if strings.Contains(filename, "/") {
					parts := strings.Split(filename, "/")
					filename = parts[len(parts)-1]
				}
				return "", filename
			},
		})
	} else {
		logrusLogger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
			ForceColors:     true,
		})
	}

	// Add caller information
	logrusLogger.SetReportCaller(true)

	// Set up the global logger
	//In Go, if a type implements all the methods of a certain interface, then it automatically implements this interface, and you can use it as an interface type.
	//That is to say, LogrusLogger can be assigned to a variable of type Logger:
	goclog.SetGlobalLogger(&LogrusLogger{logger: logrusLogger})
	return nil
}

type dailyFileWriter struct {
	mu        sync.Mutex
	baseDir   string
	current   string
	file      *os.File
	maxAgeDay int
}

func newDailyFileWriter(baseDir string, maxAgeDay int) *dailyFileWriter {
	return &dailyFileWriter{
		baseDir:   baseDir,
		maxAgeDay: maxAgeDay,
	}
}

func (w *dailyFileWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if err := w.rotateIfNeeded(); err != nil {
		return 0, err
	}
	return w.file.Write(p)
}

func (w *dailyFileWriter) rotateIfNeeded() error {
	date := time.Now().Format("2006-01-02")
	if w.file != nil && w.current == date {
		return nil
	}

	if w.file != nil {
		_ = w.file.Close()
		w.file = nil
	}

	recordDir := filepath.Join(w.baseDir, "record")
	if err := os.MkdirAll(recordDir, 0755); err != nil {
		return err
	}

	filename := filepath.Join(recordDir, date+".log")
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}

	w.file = file
	w.current = date
	w.cleanupOldFiles(recordDir)
	return nil
}

func (w *dailyFileWriter) cleanupOldFiles(recordDir string) {
	if w.maxAgeDay <= 0 {
		return
	}
	entries, err := os.ReadDir(recordDir)
	if err != nil {
		return
	}
	cutoff := time.Now().AddDate(0, 0, -w.maxAgeDay)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".log") || len(name) < len("2006-01-02.log") {
			continue
		}
		datePart := strings.TrimSuffix(name, ".log")
		parsed, err := time.Parse("2006-01-02", datePart)
		if err != nil {
			continue
		}
		if parsed.Before(cutoff) {
			_ = os.Remove(filepath.Join(recordDir, name))
		}
	}
}

func (l *LogrusLogger) Debug(args ...interface{}) {
	l.logger.Debug(args...)
}

func (l *LogrusLogger) Debugf(format string, args ...interface{}) {
	l.logger.Debugf(format, args...)
}

func (l *LogrusLogger) Info(args ...interface{}) {
	l.logger.Info(args...)
}

func (l *LogrusLogger) Infof(format string, args ...interface{}) {
	l.logger.Infof(format, args...)
}

func (l *LogrusLogger) Warn(args ...interface{}) {
	l.logger.Warn(args...)
}

func (l *LogrusLogger) Warnf(format string, args ...interface{}) {
	l.logger.Warnf(format, args...)
}

func (l *LogrusLogger) Error(args ...interface{}) {
	l.logger.Error(args...)
}

func (l *LogrusLogger) Errorf(format string, args ...interface{}) {
	l.logger.Errorf(format, args...)
}

func (l *LogrusLogger) Fatal(args ...interface{}) {
	l.logger.Fatal(args...)
}

func (l *LogrusLogger) Fatalf(format string, args ...interface{}) {
	l.logger.Fatalf(format, args...)
}

func (l *LogrusLogger) Panic(args ...interface{}) {
	l.logger.Panic(args...)
}

func (l *LogrusLogger) Panicf(format string, args ...interface{}) {
	l.logger.Panicf(format, args...)
}

func (l *LogrusLogger) WithField(key string, value interface{}) goclog.Logger {
	return &LogrusLogger{logger: l.logger.WithField(key, value).Logger}
}

func (l *LogrusLogger) WithFields(fields map[string]interface{}) goclog.Logger {
	return &LogrusLogger{logger: l.logger.WithFields(fields).Logger}
}

func (l *LogrusLogger) WithContext(ctx context.Context) goclog.Logger {
	if requestID, ok := ctx.Value("request_id").(string); ok {
		return l.WithField("request_id", requestID)
	}
	return l
}
