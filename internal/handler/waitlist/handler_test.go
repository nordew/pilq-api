package waitlist

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"pilq/internal/handler"
	"pilq/internal/handler/middleware"
	"pilq/pkg/apperr"
)

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m, goleak.IgnoreAnyFunction("github.com/valyala/fasthttp.updateServerDate.func1"))
}

type mockService struct {
	applyFn func(ctx context.Context, email string) error
}

func (m *mockService) Apply(ctx context.Context, email string) error {
	return m.applyFn(ctx, email)
}

func setupApp(svc WaitlistService) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.ErrorHandler,
	})
	h := NewHandler(svc)
	h.Register(app)
	return app
}

func doPost(t *testing.T, app *fiber.App, body any) (*http.Response, handler.Response) {
	t.Helper()

	b, err := json.Marshal(body)
	require.NoError(t, err)

	req, err := http.NewRequest(http.MethodPost, "/waitlist", bytes.NewReader(b))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)

	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	var result handler.Response
	require.NoError(t, json.Unmarshal(respBody, &result))

	return resp, result
}

func TestHandler_Apply(t *testing.T) {
	tests := []struct {
		name       string
		body       any
		svcErr     error
		wantStatus int
		wantError  string
		wantData   bool
	}{
		{
			name:       "success",
			body:       applyRequest{Email: "user@example.com"},
			wantStatus: http.StatusCreated,
			wantData:   true,
		},
		{
			name:       "empty_email",
			body:       applyRequest{Email: ""},
			wantStatus: http.StatusBadRequest,
			wantError:  "email is required",
		},
		{
			name:       "missing_body",
			body:       map[string]any{},
			wantStatus: http.StatusBadRequest,
			wantError:  "email is required",
		},
		{
			name:       "service_bad_request",
			body:       applyRequest{Email: "bad"},
			svcErr:     apperr.BadRequest("invalid email address"),
			wantStatus: http.StatusBadRequest,
			wantError:  "invalid email address",
		},
		{
			name:       "service_internal_error",
			body:       applyRequest{Email: "user@example.com"},
			svcErr:     apperr.Internal("waitlist.Apply", io.ErrUnexpectedEOF),
			wantStatus: http.StatusInternalServerError,
			wantError:  "internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockService{
				applyFn: func(_ context.Context, _ string) error {
					return tt.svcErr
				},
			}

			app := setupApp(svc)
			resp, result := doPost(t, app, tt.body)

			assert.Equal(t, tt.wantStatus, resp.StatusCode)

			if tt.wantError != "" {
				assert.Equal(t, tt.wantError, result.Error)
				assert.Nil(t, result.Data)
				return
			}

			if tt.wantData {
				assert.NotNil(t, result.Data)
				assert.Empty(t, result.Error)
			}
		})
	}
}
