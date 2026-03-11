package logger

import (
	"context"

	"go.uber.org/zap"
)

type ctxKey struct{}

func WithLogger(ctx context.Context, l Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, l)
}

func WithRayID(ctx context.Context, rayID string) context.Context {
	return WithLogger(ctx, FromContext(ctx).With(zap.String("ray_id", rayID)))
}

func FromContext(ctx context.Context) Logger {
	if l, ok := ctx.Value(ctxKey{}).(Logger); ok {
		return l
	}
	return Nop()
}

func Layer(ctx context.Context, name string) Logger {
	return FromContext(ctx).Named(name)
}
