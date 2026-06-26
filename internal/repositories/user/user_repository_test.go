package user

import (
	"github.com/stretchr/testify/assert"
	"testing"

	"payment-service/internal/models"
)

// TestGetUser tests the GetUser method.
func TestGetUser(t *testing.T) {
	repo := New([]models.User{
		{UserID: "U1", AccountNumber: "URN1001", Balance: 1000.0},
		{UserID: "U2", AccountNumber: "URN1002", Balance: 500.0},
	})

	testCases := []struct {
		desc        string
		account     string
		expected    *models.User
		expectError bool
	}{
		{
			desc:        "Valid account URN1001",
			account:     "URN1001",
			expected:    &models.User{UserID: "U1", AccountNumber: "URN1001", Balance: 1000.0},
			expectError: false,
		},
		{
			desc:        "Valid account URN1002",
			account:     "URN1002",
			expected:    &models.User{UserID: "U2", AccountNumber: "URN1002", Balance: 500.0},
			expectError: false,
		},
		{
			desc:        "Account not found",
			account:     "URN9999",
			expected:    nil,
			expectError: true,
		},
	}

	for i, tc := range testCases {
		user, err := repo.GetUser(tc.account)
		if tc.expectError {
			if err == nil {
				t.Errorf("[%d] %s: expected error, got nil", i, tc.desc)
			}
		} else {
			if err != nil {
				t.Errorf("[%d] %s: unexpected error: %v", i, tc.desc, err)
			}
			if user.AccountNumber != tc.expected.AccountNumber || user.Balance != tc.expected.Balance {
				t.Errorf("[%d] %s: expected user %v, got %v", i, tc.desc, tc.expected, user)
			}
		}
	}
}

// TestGetAllUsers tests the GetAllUsers method.
func TestGetAllUsers(t *testing.T) {
	initialUsers := []models.User{
		{UserID: "U1", AccountNumber: "URN1001", Balance: 1000.0},
		{UserID: "U2", AccountNumber: "URN1002", Balance: 500.0},
	}
	repo := New(initialUsers)
	users := repo.GetAllUsers()
	assert.Equal(t, len(initialUsers), len(users), "expected number of users")
	for _, expected := range initialUsers {
		found := false
		for _, u := range users {
			if u.AccountNumber == expected.AccountNumber && u.Balance == expected.Balance {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected user with account %s not found", expected.AccountNumber)
		}
	}
}

// TestIncrementUserBalance tests IncrementUserBalance.
func TestIncrementUserBalance(t *testing.T) {
	repo := New([]models.User{
		{UserID: "U1", AccountNumber: "URN1001", Balance: 1000.0},
	})
	testCases := []struct {
		desc        string
		account     string
		amount      float64
		expectedBal float64
		expectError bool
	}{
		{"Increment balance successfully", "URN1001", 250.0, 1250.0, false},
		{"Account not found for increment", "URN9999", 100.0, 0, true},
	}

	for i, tc := range testCases {
		err := repo.IncrementUserBalance(tc.account, tc.amount)
		if tc.expectError {
			if err == nil {
				t.Errorf("[%d] %s: expected error, got nil", i, tc.desc)
			}
		} else {
			if err != nil {
				t.Errorf("[%d] %s: unexpected error: %v", i, tc.desc, err)
			}
			user, _ := repo.GetUser(tc.account)
			assert.Equal(t, tc.expectedBal, user.Balance, "[%d] %s", i, tc.desc)
		}
	}
}

// TestDecrementUserBalance tests DecrementUserBalance.
func TestDecrementUserBalance(t *testing.T) {
	repo := New([]models.User{
		{UserID: "U1", AccountNumber: "URN1001", Balance: 1000.0},
	})
	testCases := []struct {
		desc        string
		account     string
		amount      float64
		expectedBal float64
		expectError bool
	}{
		{"Decrement balance successfully", "URN1001", 300.0, 700.0, false},
		{"Insufficient funds for decrement", "URN1001", 1500.0, 1000.0, true},
		{"Account not found for decrement", "URN9999", 100.0, 0, true},
	}

	for i, tc := range testCases {
		err := repo.DecrementUserBalance(tc.account, tc.amount)
		if tc.expectError {
			if err == nil {
				t.Errorf("[%d] %s: expected error, got nil", i, tc.desc)
			}
		} else {
			if err != nil {
				t.Errorf("[%d] %s: unexpected error: %v", i, tc.desc, err)
			}
			user, _ := repo.GetUser(tc.account)
			assert.Equal(t, tc.expectedBal, user.Balance, "[%d] %s", i, tc.desc)
		}
	}
}
