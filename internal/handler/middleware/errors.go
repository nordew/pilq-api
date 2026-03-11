package middleware

import (
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"pilq/internal/handler"
	"pilq/pkg/apperr"
	"pilq/pkg/logger"
)

func ErrorHandler(c fiber.Ctx, err error) error {
	if err == nil {
		return nil
	}

	l := logger.FromContext(c.Context())
	status := apperr.HTTPStatus(err)
	msg := apperr.MessageOf(err)
	op := apperr.OpOf(err)

	fields := make([]zap.Field, 0, 4)
	fields = append(fields, zap.Int("status", status))
	if op != "" {
		fields = append(fields, zap.String("op", op))
	}
	fields = append(fields,
		zap.String("method", c.Method()),
		zap.String("path", c.Path()),
	)

	if !apperr.IsClient(err) {
		fields = append(fields, zap.Error(err))
		l.Error(msg, fields...)
		return handler.Err(c, status, msg)
	}

	l.Debug(msg, fields...)

	return handler.Err(c, status, msg)
}
