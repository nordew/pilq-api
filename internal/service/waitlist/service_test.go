package waitlist

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	waitliststorage "pilq/internal/storage/waitlist"
	"pilq/pkg/apperr"
)

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

type mockStorage struct {
	createFn func(ctx context.Context, email string) error
}

func (m *mockStorage) Create(ctx context.Context, email string) error {
	return m.createFn(ctx, email)
}

type mockEmailSender struct {
	sendFn func(ctx context.Context, email string) error
}

func (m *mockEmailSender) SendWaitlistConfirmation(ctx context.Context, email string) error {
	return m.sendFn(ctx, email)
}

func TestService_Apply(t *testing.T) {
	tests := []struct {
		name      string
		email     string
		storage   *mockStorage
		sender    *mockEmailSender
		wantErr   bool
		wantKind  apperr.Kind
		emailSent bool
	}{
		{
			name:  "success",
			email: "user@example.com",
			storage: &mockStorage{
				createFn: func(_ context.Context, _ string) error { return nil },
			},
			sender: &mockEmailSender{
				sendFn: func(_ context.Context, _ string) error { return nil },
			},
			emailSent: true,
		},
		{
			name:  "invalid_email",
			email: "not-an-email",
			storage: &mockStorage{
				createFn: func(_ context.Context, _ string) error {
					t.Fatal("storage should not be called for invalid email")
					return nil
				},
			},
			sender: &mockEmailSender{
				sendFn: func(_ context.Context, _ string) error {
					t.Fatal("email should not be sent for invalid email")
					return nil
				},
			},
			wantErr:  true,
			wantKind: apperr.KindBadRequest,
		},
		{
			name:  "empty_email",
			email: "",
			storage: &mockStorage{
				createFn: func(_ context.Context, _ string) error {
					t.Fatal("storage should not be called for empty email")
					return nil
				},
			},
			sender: &mockEmailSender{
				sendFn: func(_ context.Context, _ string) error {
					t.Fatal("email should not be sent for empty email")
					return nil
				},
			},
			wantErr:  true,
			wantKind: apperr.KindBadRequest,
		},
		{
			name:  "duplicate_email_returns_nil",
			email: "dup@example.com",
			storage: &mockStorage{
				createFn: func(_ context.Context, _ string) error {
					return waitliststorage.ErrAlreadyExists
				},
			},
			sender: &mockEmailSender{
				sendFn: func(_ context.Context, _ string) error {
					t.Fatal("email should not be sent for duplicate")
					return nil
				},
			},
			wantErr: false,
		},
		{
			name:  "storage_error",
			email: "user@example.com",
			storage: &mockStorage{
				createFn: func(_ context.Context, _ string) error {
					return errors.New("connection refused")
				},
			},
			sender: &mockEmailSender{
				sendFn: func(_ context.Context, _ string) error {
					t.Fatal("email should not be sent on storage error")
					return nil
				},
			},
			wantErr:  true,
			wantKind: apperr.KindInternal,
		},
		{
			name:  "email_send_failure_does_not_fail_apply",
			email: "user@example.com",
			storage: &mockStorage{
				createFn: func(_ context.Context, _ string) error { return nil },
			},
			sender: &mockEmailSender{
				sendFn: func(_ context.Context, _ string) error {
					return errors.New("smtp timeout")
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var wg sync.WaitGroup
			svc := NewService(tt.storage, tt.sender, &wg)

			err := svc.Apply(context.Background(), tt.email)
			wg.Wait()

			if tt.wantErr {
				require.Error(t, err)
				assert.Equal(t, tt.wantKind, apperr.KindOf(err))
				return
			}

			require.NoError(t, err)
		})
	}
}
