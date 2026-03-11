package handler

import "github.com/gofiber/fiber/v3"

type Response struct {
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

func OK(c fiber.Ctx, data any) error {
	return c.Status(fiber.StatusOK).JSON(Response{Data: data})
}

func Created(c fiber.Ctx, data any) error {
	return c.Status(fiber.StatusCreated).JSON(Response{Data: data})
}

func Err(c fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(Response{Error: msg})
}
