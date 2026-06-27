package auth

import (
	"errors"
	"payment-service/internal/models"
	"payment-service/internal/repositories"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
)

func TestLoginSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRepo := repositories.NewMockIUserRepository(ctrl)
	mockRepo.EXPECT().GetUserByID("U1").Return(&models.User{UserID: "U1", AccountNumber: "URN1001"}, nil)

	svc := NewWithSecret(mockRepo, "secret", func() time.Time { return time.Unix(1000, 0) })
	resp, err := svc.Login("U1")
	if err != nil {
		t.Fatalf("Login error: %v", err)
	}
	if resp.Token == "" {
		t.Fatal("expected token")
	}
}

func TestLoginInvalidUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRepo := repositories.NewMockIUserRepository(ctrl)
	mockRepo.EXPECT().GetUserByID("BAD").Return(nil, errors.New("user not found"))

	svc := NewWithSecret(mockRepo, "secret", func() time.Time { return time.Unix(1000, 0) })
	if _, err := svc.Login("BAD"); err == nil {
		t.Fatal("expected error")
	}
}
