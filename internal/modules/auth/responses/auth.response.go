package responses

import "github.com/Adeyod/medicare-backend/internal/modules/users/schema"

type RegisterResponse struct {
	User *schema.User `json:"user"`
}

type LoginResponse struct {
	User         *schema.User `json:"user"`
	AccessToken  string       `json:"accessToken"`
	RefreshToken string       `json:"refreshToken"`
}
