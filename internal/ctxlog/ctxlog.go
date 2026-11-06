package ctxlog

import (
	"context"
	"log/slog"
)

type loggerCtxKey struct{}

var key = loggerCtxKey{}

// ToContext сохраняет логгер запроса под закрытым ключом контекста,
// чтобы обработчики могли дополнять логи общим идентификатором запроса.
func ToContext(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, key, logger)
}

// FromContext возвращает логгер запроса. Если его нет или он равен nil,
// используется стандартный логгер — например, при прямом вызове обработчика в тесте.
func FromContext(ctx context.Context) *slog.Logger {
	logger, ok := ctx.Value(key).(*slog.Logger)
	if !ok || logger == nil {
		return slog.Default()
	}
	return logger
}
