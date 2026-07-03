package logging

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/keszi000/external-readiness-checker/internal/config"
)

type Fields map[string]any

type Logger struct {
	out   io.Writer
	level level
	mu    sync.Mutex
}

type level int

const (
	levelDebug level = iota
	levelInfo
	levelWarn
	levelError
)

func New(cfg config.LoggingConfig) *Logger {
	return NewWithWriter(cfg, os.Stdout)
}

func NewWithWriter(cfg config.LoggingConfig, out io.Writer) *Logger {
	if out == nil {
		out = io.Discard
	}
	return &Logger{
		out:   out,
		level: parseLevel(cfg.Level),
	}
}

func (l *Logger) Debug(event string, fields Fields) {
	l.log(levelDebug, "debug", event, fields)
}

func (l *Logger) Info(event string, fields Fields) {
	l.log(levelInfo, "info", event, fields)
}

func (l *Logger) Warn(event string, fields Fields) {
	l.log(levelWarn, "warn", event, fields)
}

func (l *Logger) Error(event string, fields Fields) {
	l.log(levelError, "error", event, fields)
}

func (l *Logger) log(entryLevel level, label string, event string, fields Fields) {
	if l == nil || entryLevel < l.level {
		return
	}

	record := map[string]any{
		"ts":    time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
		"level": label,
		"event": event,
	}
	for key, value := range fields {
		record[key] = value
	}

	line, err := json.Marshal(record)
	if err != nil {
		line, _ = json.Marshal(map[string]any{
			"ts":    time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
			"level": "error",
			"event": "log_encoding_failed",
			"error": err.Error(),
		})
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	_, _ = l.out.Write(append(line, '\n'))
}

func parseLevel(value string) level {
	switch strings.ToLower(value) {
	case "debug":
		return levelDebug
	case "warn", "warning":
		return levelWarn
	case "error":
		return levelError
	default:
		return levelInfo
	}
}
