package models

import "sync"

// User represents a bank account holder.
// Transactions are based on AccountNumber.
type User struct {
	UserID        string     // For record only (not used in transactions)
	Name          string     // For record only (not used in transactions)
	AccountNumber string     // Used as key for transactions
	Balance       float64    // Balance as float64
	Mu            sync.Mutex // User-level lock for balance updates
}
