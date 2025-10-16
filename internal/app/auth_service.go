package app

import (
	"context"
	"errors"
	"time"

	"example.com/finance/internal/domain"
	"example.com/finance/internal/infra/auth"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	Users domain.UserRepo
	JWT   *auth.JWT
}

func (s *AuthService) Register(ctx context.Context, name, email, password string) (int64, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}
	return s.Users.Create(ctx, name, email, string(h))
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	u, err := s.Users.GetByEmail(ctx, email)
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", errors.New("invalid email or password")
	}

	claims := map[string]any{"sub": u.ID, "email": u.Email, "exp": time.Now().Add(time.Hour * 24).Unix()}
	token, err := s.JWT.Generate(claims)
	if err != nil {
		return "", err
	}
	return token, nil
}
