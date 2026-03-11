package resend

import _ "embed"

//go:embed templates/waitlist_confirmation.html
var waitlistConfirmationTmpl string

func waitlistConfirmationHTML(email string) string {
	return waitlistConfirmationTmpl
}
