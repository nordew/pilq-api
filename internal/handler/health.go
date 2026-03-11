package handler

import "github.com/gofiber/fiber/v3"

func Health(c fiber.Ctx) error {
	return c.SendStatus(fiber.StatusOK)
}
