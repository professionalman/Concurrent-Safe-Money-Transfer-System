package response

// BalanceResponse represents the DTO for a balance response.
type BalanceResponse struct {
	AccountNo string  `json:"account_no"` // AccountNumber
	Balance   float64 `json:"balance"`    // Balance as float64
}
