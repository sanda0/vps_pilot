package dto

// ApiTokenDto is one of a user's API tokens, without the token itself.
type ApiTokenDto struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	ExpiresAt  *int64 `json:"expires_at"`   // null: never
	LastUsedAt *int64 `json:"last_used_at"` // null: not used yet
	CreatedAt  int64  `json:"created_at"`
}

// CreateApiTokenRequest leaves out role for viewer and expires_in_days for
// the default; 0 days means the token never expires.
type CreateApiTokenRequest struct {
	Name          string `json:"name"`
	Role          string `json:"role"`
	ExpiresInDays *int   `json:"expires_in_days"`
}

// CreatedApiTokenDto is the only response that carries the token.
type CreatedApiTokenDto struct {
	ApiTokenDto
	Token string `json:"token"`
}
