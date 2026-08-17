package service

import (
	"crypto/subtle"

	"survey-api/internal/config"
	"survey-api/internal/pkg/apperror"
	"survey-api/internal/pkg/jwtutil"
)

type AuthService struct {
	config config.Config
}

func NewAuthService(config config.Config) *AuthService {
	return &AuthService{config: config}
}

type LoginInput struct {
	Username string
	Password string
}

type LoginResult struct {
	Token string `json:"token"`
}

func (s *AuthService) Login(input LoginInput) (*LoginResult, error) {
	usernameOK := subtle.ConstantTimeCompare([]byte(input.Username), []byte(s.config.AdminUsername)) == 1
	passwordOK := subtle.ConstantTimeCompare([]byte(input.Password), []byte(s.config.AdminPassword)) == 1
	if !usernameOK || !passwordOK {
		return nil, apperror.Unauthorized("invalid_credentials", "invalid username or password")
	}

	token, err := jwtutil.Generate(s.config.JWTSecret, s.config.AdminUsername, s.config.JWTExpire)
	if err != nil {
		return nil, apperror.Internal("token_generation_failed", "failed to generate token")
	}
	return &LoginResult{Token: token}, nil
}
