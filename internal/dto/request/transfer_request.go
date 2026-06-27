package request

// TransferRequest represents the DTO for a money transfer request.
type TransferRequest struct {
	From          string `json:"from"`
	To            string `json:"to"`
	AmountInPaise int64  `json:"amount_in_paise" binding:"required,gt=0"`
}
