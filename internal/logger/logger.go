package logger

import (
	"log/slog"
	"os"
)

type Logger struct {
	slog *slog.Logger
}

func New() *Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	return &Logger{slog: slog.New(handler)}
}

func (l *Logger) Info(msg string, fields ...any) {
	l.slog.Info(msg, flattenFields(fields)...)
}

func (l *Logger) Error(msg string, fields ...any) {
	l.slog.Error(msg, flattenFields(fields)...)
}

func (l *Logger) Warn(msg string, fields ...any) {
	l.slog.Warn(msg, flattenFields(fields)...)
}

func (l *Logger) Debug(msg string, fields ...any) {
	l.slog.Debug(msg, flattenFields(fields)...)
}

func flattenFields(fields []any) []any {
	var result []any
	for _, f := range fields {
		if attr, ok := f.(slog.Attr); ok {
			result = append(result, attr.Key, attr.Value.Any())
		} else {
			result = append(result, f)
		}
	}
	return result
}
