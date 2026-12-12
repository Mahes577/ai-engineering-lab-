package auth

import (
    "time"
    "github.com/google/uuid"
)

type User struct {
    ID uuid.UUID `json:"id"`
    Email string `json:"email"`
    DisplayName string `json:"display_name"`
    EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type TokenPair struct {
    AccessToken string `json:"access_token"`
    RefreshToken string `json:"refresh_token"`
    TokenType string `json:"token_type"`
    ExpiresIn int64 `json:"expires_in"`
}
