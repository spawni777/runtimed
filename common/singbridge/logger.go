package singbridge

import (
	"context"

	"github.com/sagernet/sing/common/logger"
	"github.com/xtls/runtimed-core/common/errors"
)

var _ logger.ContextLogger = (*RuntimedLogger)(nil)

type RuntimedLogger struct {
	newError func(values ...any) *errors.Error
}

func NewLogger(newErrorFunc func(values ...any) *errors.Error) *RuntimedLogger {
	return &RuntimedLogger{
		newErrorFunc,
	}
}

func (l *RuntimedLogger) Trace(args ...any) {
}

func (l *RuntimedLogger) Debug(args ...any) {
	errors.LogDebug(context.Background(), args...)
}

func (l *RuntimedLogger) Info(args ...any) {
	errors.LogInfo(context.Background(), args...)
}

func (l *RuntimedLogger) Warn(args ...any) {
	errors.LogWarning(context.Background(), args...)
}

func (l *RuntimedLogger) Error(args ...any) {
	errors.LogError(context.Background(), args...)
}

func (l *RuntimedLogger) Fatal(args ...any) {
}

func (l *RuntimedLogger) Panic(args ...any) {
}

func (l *RuntimedLogger) TraceContext(ctx context.Context, args ...any) {
}

func (l *RuntimedLogger) DebugContext(ctx context.Context, args ...any) {
	errors.LogDebug(ctx, args...)
}

func (l *RuntimedLogger) InfoContext(ctx context.Context, args ...any) {
	errors.LogInfo(ctx, args...)
}

func (l *RuntimedLogger) WarnContext(ctx context.Context, args ...any) {
	errors.LogWarning(ctx, args...)
}

func (l *RuntimedLogger) ErrorContext(ctx context.Context, args ...any) {
	errors.LogError(ctx, args...)
}

func (l *RuntimedLogger) FatalContext(ctx context.Context, args ...any) {
}

func (l *RuntimedLogger) PanicContext(ctx context.Context, args ...any) {
}
