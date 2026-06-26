package transfer

import (
	"errors"
	"payment-service/internal/dto/request"
	"payment-service/internal/dto/response"
	"payment-service/internal/logs"
	"payment-service/internal/repositories"
	"payment-service/internal/services"
)

type transferService struct {
	repo repositories.IUserRepository
}

// New returns a services.ITransferService interface.
func New(repo repositories.IUserRepository) services.ITransferService {
	return &transferService{repo: repo}
}

func (s *transferService) GetBalance(account string) (*response.BalanceResponse, error) {
	logs.GetLogger().Info("Fetching balance for account: ", account)
	user, err := s.repo.GetUser(account)
	if err != nil {
		logs.GetLogger().Error("GetBalance error: ", err)
		return nil, err
	}
	// Locking here for consistent read.
	user.Mu.Lock()
	balance := user.Balance
	user.Mu.Unlock()
	return &response.BalanceResponse{AccountNo: user.AccountNumber, Balance: balance}, nil
}

func (s *transferService) Transfer(req request.TransferRequest) (*response.TransferResponse, error) {
	if req.From == "" || req.To == "" {
		return nil, errors.New("from and to account numbers cannot be empty")
	}

	if req.From == req.To {
		return nil, errors.New("cannot transfer to the same user")
	}

	if req.Amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	logs.GetLogger().Infof("Initiating transfer of %.2f from %s to %s", req.Amount, req.From, req.To)

	fromUser, err := s.repo.GetUser(req.From)
	if err != nil {
		return nil, err
	}

	toUser, err := s.repo.GetUser(req.To)
	if err != nil {
		return nil, err
	}

	// Lock users in intrinsic order to avoid deadlocks
	if req.From < req.To {
		fromUser.Mu.Lock()
		toUser.Mu.Lock()
	} else {
		toUser.Mu.Lock()
		fromUser.Mu.Lock()
	}
	defer fromUser.Mu.Unlock()
	defer toUser.Mu.Unlock()

	if fromUser.Balance < req.Amount {
		return nil, errors.New("insufficient funds")
	}

	err = s.repo.DecrementUserBalance(req.From, req.Amount)
	if err != nil {
		return nil, err
	}
	err = s.repo.IncrementUserBalance(req.To, req.Amount)
	if err != nil {
		return nil, err
	}

	logs.GetLogger().Infof("Transfer successful: %.2f from %s to %s", req.Amount, req.From, req.To)

	return &response.TransferResponse{Message: "transfer successful"}, nil
}
