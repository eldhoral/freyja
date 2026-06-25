package logger

import "log/slog"

func ToField(key string, value any) slog.Attr {
	return slog.Any(key, value)
}
