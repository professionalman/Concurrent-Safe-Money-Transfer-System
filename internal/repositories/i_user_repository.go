package repositories

import "payment-service/internal/models"

// IUserRepository defines the interface for user data storage.
type IUserRepository interface {
	GetUser(account string) (*models.User, error)
	GetAllUsers() []*models.User
	DecrementUserBalance(account string, amount float64) error
	IncrementUserBalance(account string, amount float64) error
}
