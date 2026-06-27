package request

// LoginRequest represents the DTO for a login request.
type LoginRequest struct {
	UserID string `json:"user_id" binding:"required"`
}
