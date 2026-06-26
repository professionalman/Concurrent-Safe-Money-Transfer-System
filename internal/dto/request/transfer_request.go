package request

// TransferRequest represents the DTO for a money transfer request.
type TransferRequest struct {
	From   string  `json:"from"` // Sender's AccountNumber
	To     string  `json:"to"`   // Receiver's AccountNumber
	Amount float64 `json:"amount"`
}
