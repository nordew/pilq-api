package waitlist

import (
	"context"
	"errors"
	"net/mail"
	"sync"

	"go.uber.org/zap"

	waitliststorage "pilq/internal/storage/waitlist"
	"pilq/pkg/apperr"
	"pilq/pkg/logger"
)

type Storage interface {
	Create(ctx context.Context, email string) error
}

type EmailSender interface {
	SendWaitlistConfirmation(ctx context.Context, email string) error
}

type Service struct {
	storage Storage
	email   EmailSender
	wg      *sync.WaitGroup
}

func NewService(s Storage, e EmailSender, wg *sync.WaitGroup) *Service {
	return &Service{
		storage: s,
		email:   e,
		wg:      wg,
	}
}

func (s *Service) Apply(ctx context.Context, email string) error {
	const op = "waitlist.Apply"

	if _, err := mail.ParseAddress(email); err != nil {
		return apperr.BadRequest("invalid email address")
	}

	if err := s.storage.Create(ctx, email); err != nil {
		if errors.Is(err, waitliststorage.ErrAlreadyExists) {
			return nil
		}
		
		return apperr.Internal(op, err)
	}

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		if err := s.email.SendWaitlistConfirmation(context.WithoutCancel(ctx), email); err != nil {
			logger.FromContext(ctx).Error("sending waitlist email", zap.String("op", op), zap.Error(err))
		}
	}()

	return nil
}
