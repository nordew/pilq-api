package waitlist

type applyRequest struct {
	Email string `json:"email"`
}

type applyResponse struct {
	Message string `json:"message"`
}
