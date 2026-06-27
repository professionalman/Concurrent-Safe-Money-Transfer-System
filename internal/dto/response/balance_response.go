package response

// BalanceResponse represents the DTO for a balance response.
type BalanceResponse struct {
	AccountNo string `json:"account_no"`
	Balance   string `json:"balance"`
}
