package repositories

import "payment-service/internal/models"

// IUserRepository defines the interface for user data storage.
type IUserRepository interface {
	GetUser(account string) (*models.User, error)
	GetUserByID(userID string) (*models.User, error)
	GetAllUsers() []*models.User
	DecrementUserBalance(account string, amountInPaise int64) error
	IncrementUserBalance(account string, amountInPaise int64) error
}
