package resend

import (
	"context"
	"fmt"

	sdk "github.com/resend/resend-go/v2"

	"pilq/internal/config"
)

type Client struct {
	sdk  *sdk.Client
	from string
}

func NewClient(cfg config.Resend) *Client {
	return &Client{
		sdk:  sdk.NewClient(cfg.APIKey),
		from: cfg.FromAddress,
	}
}

func (c *Client) SendWaitlistConfirmation(ctx context.Context, email string) error {
	params := &sdk.SendEmailRequest{
		From:    c.from,
		To:      []string{email},
		Subject: "You're on the pilq waitlist!",
		Html:    waitlistConfirmationHTML(email),
	}

	_, err := c.sdk.Emails.SendWithContext(ctx, params)
	if err != nil {
		return fmt.Errorf("sending waitlist confirmation to %s: %w", email, err)
	}

	return nil
}
