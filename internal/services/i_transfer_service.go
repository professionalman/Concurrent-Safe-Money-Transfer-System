package services

import (
	"payment-service/internal/dto/request"
	"payment-service/internal/dto/response"
)

// ITransferService defines the interface for the transfer service.
type ITransferService interface {
	GetBalance(account string) (*response.BalanceResponse, error)
	Transfer(req request.TransferRequest) (*response.TransferResponse, error)
}
