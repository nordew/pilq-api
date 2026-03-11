package waitlist

import (
	"context"

	"github.com/gofiber/fiber/v3"

	"pilq/internal/handler"
	"pilq/pkg/apperr"
)

type WaitlistService interface {
	Apply(ctx context.Context, email string) error
}

type Handler struct {
	svc WaitlistService
}

func NewHandler(svc WaitlistService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Register(router fiber.Router) {
	router.Post("/waitlist", h.apply)
}

func (h *Handler) apply(c fiber.Ctx) error {
	var req applyRequest
	if err := c.Bind().Body(&req); err != nil {
		return apperr.BadRequest("invalid request body")
	}

	if req.Email == "" {
		return apperr.BadRequest("email is required")
	}

	if err := h.svc.Apply(c.Context(), req.Email); err != nil {
		return err
	}

	return handler.Created(c, applyResponse{Message: "you're on the waitlist"})
}
