package user

import (
	"errors"
	"payment-service/internal/models"
	"payment-service/internal/repositories"
)

type userRepo struct {
	users map[string]*models.User // keyed by AccountNumber
}

// New returns a repositories.IUserRepository.
func New(initialUsers []models.User) repositories.IUserRepository {
	repo := &userRepo{users: make(map[string]*models.User)}
	for _, u := range initialUsers {
		// Create a local copy for each user.
		userCopy := u
		repo.users[u.AccountNumber] = &userCopy
	}
	return repo
}

func (r *userRepo) GetUser(account string) (*models.User, error) {
	user, exists := r.users[account]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (r *userRepo) GetUserByID(userID string) (*models.User, error) {
	for _, user := range r.users {
		if user.UserID == userID {
			return user, nil
		}
	}
	return nil, errors.New("user not found")
}

func (r *userRepo) GetAllUsers() []*models.User {
	var list []*models.User
	for _, u := range r.users {
		list = append(list, u)
	}
	return list
}

func (r *userRepo) DecrementUserBalance(account string, amountInPaise int64) error {
	user, exists := r.users[account]
	if !exists {
		return errors.New("user not found")
	}
	// Caller must lock the user.
	if user.BalanceInPaise < amountInPaise {
		return errors.New("insufficient funds")
	}
	user.BalanceInPaise -= amountInPaise
	return nil
}

func (r *userRepo) IncrementUserBalance(account string, amountInPaise int64) error {
	user, exists := r.users[account]
	if !exists {
		return errors.New("user not found")
	}
	// Caller must lock the user.
	user.BalanceInPaise += amountInPaise
	return nil
}
