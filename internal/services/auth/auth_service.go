package auth

import (
	"errors"
	"payment-service/internal/dto/response"
	"payment-service/internal/jwtutil"
	"payment-service/internal/repositories"
	"time"
)

const tokenTTL = time.Hour

type Service struct {
	repo   repositories.IUserRepository
	secret string
	now    func() time.Time
}

func New(repo repositories.IUserRepository) *Service {
	return &Service{repo: repo, secret: jwtutil.SecretFromEnv(), now: time.Now}
}

func NewWithSecret(repo repositories.IUserRepository, secret string, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{repo: repo, secret: secret, now: now}
}

func (s *Service) Login(userID string) (*response.LoginResponse, error) {
	if userID == "" {
		return nil, errors.New("user not found")
	}

	user, err := s.repo.GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	token, err := jwtutil.GenerateToken(s.secret, user.UserID, user.AccountNumber, s.now().Add(tokenTTL))
	if err != nil {
		return nil, err
	}

	return &response.LoginResponse{Token: token}, nil
}
