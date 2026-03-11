package middleware

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"pilq/pkg/logger"
)

const HeaderRayID = "X-Ray-Id"

func RayID() fiber.Handler {
	return func(c fiber.Ctx) error {
		rayID := c.Get(HeaderRayID)
		if rayID == "" {
			rayID = uuid.NewString()
		}

		ctx := logger.WithRayID(c.Context(), rayID)
		c.SetContext(ctx)

		c.Set(HeaderRayID, rayID)

		return c.Next()
	}
}
