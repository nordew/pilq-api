package handler

import "github.com/gofiber/fiber/v3"

type rootResponse struct {
	App  string `json:"app"`
	Docs string `json:"docs"`
}

func Root(c fiber.Ctx) error {
	return OK(c, rootResponse{
		App:  "pilq",
		Docs: "/docs",
	})
}
