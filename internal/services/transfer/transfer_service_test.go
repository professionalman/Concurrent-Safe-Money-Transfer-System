package transfer

import (
	"errors"
	"payment-service/internal/dto/request"
	"payment-service/internal/dto/response"
	"payment-service/internal/models"
	"payment-service/internal/repositories"
	"payment-service/internal/services"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

// setupMockTransferService initializes the mock repository and returns the service.
func setupMockTransferService(t *testing.T) (*repositories.MockIUserRepository, services.ITransferService) {
	ctrl := gomock.NewController(t)
	mockRepo := repositories.NewMockIUserRepository(ctrl)
	svc := New(mockRepo)
	return mockRepo, svc
}

func TestTransferService_Transfer(t *testing.T) {
	testCases := []struct {
		desc              string
		req               request.TransferRequest
		mockUsers         map[string]*models.User
		mockGetUserErrors map[string]error
		wantResp          *response.TransferResponse
		wantErr           error
	}{
		{
			desc: "Successful transfer",
			req:  request.TransferRequest{From: "URN1001", To: "URN1002", AmountInPaise: 20000},
			mockUsers: map[string]*models.User{
				"URN1001": {UserID: "U1", AccountNumber: "URN1001", BalanceInPaise: 100000},
				"URN1002": {UserID: "U2", AccountNumber: "URN1002", BalanceInPaise: 50000},
			},
			mockGetUserErrors: map[string]error{},
			wantResp:          &response.TransferResponse{Message: "transfer successful"},
			wantErr:           nil,
		},
		{
			desc:     "Empty 'From' account error",
			req:      request.TransferRequest{From: "", To: "URN1002", AmountInPaise: 10000},
			wantResp: nil,
			wantErr:  errors.New("from and to account numbers cannot be empty"),
		},
		{
			desc:     "Empty 'To' account error",
			req:      request.TransferRequest{From: "URN1001", To: "", AmountInPaise: 10000},
			wantResp: nil,
			wantErr:  errors.New("from and to account numbers cannot be empty"),
		},
		{
			desc: "Another successful transfer (reverse accounts)",
			req:  request.TransferRequest{From: "URN1002", To: "URN1001", AmountInPaise: 20000},
			mockUsers: map[string]*models.User{
				"URN1001": {UserID: "U1", AccountNumber: "URN1001", BalanceInPaise: 50000},
				"URN1002": {UserID: "U2", AccountNumber: "URN1002", BalanceInPaise: 100000},
			},
			mockGetUserErrors: map[string]error{},
			wantResp:          &response.TransferResponse{Message: "transfer successful"},
			wantErr:           nil,
		},
		{
			desc:     "Self transfer error",
			req:      request.TransferRequest{From: "URN1001", To: "URN1001", AmountInPaise: 10000},
			wantResp: nil,
			wantErr:  errors.New("cannot transfer to the same user"),
		},
		{
			desc:     "Negative amount error",
			req:      request.TransferRequest{From: "URN1001", To: "URN1002", AmountInPaise: -5000},
			wantResp: nil,
			wantErr:  errors.New("amount must be positive"),
		},
		{
			desc: "Insufficient funds",
			req:  request.TransferRequest{From: "URN1001", To: "URN1002", AmountInPaise: 200000},
			mockUsers: map[string]*models.User{
				"URN1001": {UserID: "U1", AccountNumber: "URN1001", BalanceInPaise: 10000},
				"URN1002": {UserID: "U2", AccountNumber: "URN1002", BalanceInPaise: 50000},
			},
			mockGetUserErrors: map[string]error{},
			wantResp:          nil,
			wantErr:           errors.New("insufficient funds"),
		},
		{
			desc:              "Sender account not found",
			req:               request.TransferRequest{From: "URN9999", To: "URN1002", AmountInPaise: 20000},
			mockGetUserErrors: map[string]error{"URN9999": errors.New("user not found")},
			wantResp:          nil,
			wantErr:           errors.New("user not found"),
		},
		{
			desc: "Receiver account not found",
			req:  request.TransferRequest{From: "URN1001", To: "URN9999", AmountInPaise: 20000},
			mockUsers: map[string]*models.User{
				"URN1001": {UserID: "U1", AccountNumber: "URN1001", BalanceInPaise: 100000},
			},
			mockGetUserErrors: map[string]error{"URN1001": nil, "URN9999": errors.New("user not found")},
			wantResp:          nil,
			wantErr:           errors.New("user not found"),
		},
	}

	for i, tc := range testCases {
		mockRepo, svc := setupMockTransferService(t)

		if tc.mockUsers != nil || len(tc.mockGetUserErrors) > 0 {
			mockRepo.EXPECT().GetUser(tc.req.From).
				Return(tc.mockUsers[tc.req.From], tc.mockGetUserErrors[tc.req.From]).AnyTimes()
			mockRepo.EXPECT().GetUser(tc.req.To).
				Return(tc.mockUsers[tc.req.To], tc.mockGetUserErrors[tc.req.To]).AnyTimes()
		}

		if tc.wantErr == nil {
			mockRepo.EXPECT().DecrementUserBalance(tc.req.From, tc.req.AmountInPaise).Return(nil).AnyTimes()
			mockRepo.EXPECT().IncrementUserBalance(tc.req.To, tc.req.AmountInPaise).Return(nil).AnyTimes()
		}

		resp, err := svc.Transfer(tc.req)

		if tc.wantErr != nil {
			assert.EqualError(t, err, tc.wantErr.Error(), "[%d] %s", i, tc.desc)
			assert.Nil(t, resp, "[%d] %s", i, tc.desc)
		} else {
			assert.NoError(t, err, "[%d] %s", i, tc.desc)
			assert.Equal(t, tc.wantResp.Message, resp.Message, "[%d] %s", i, tc.desc)
		}
	}
}

// TestTransferService_GetBalance tests the GetBalance method using a mock repository.
func TestTransferService_GetBalance(t *testing.T) {
	mockRepo, svc := setupMockTransferService(t)

	testCases := []struct {
		desc     string
		account  string
		mockUser *models.User
		mockErr  error
		wantResp *response.BalanceResponse
		wantErr  error
	}{
		{
			desc:     "Successful balance fetch",
			account:  "URN1001",
			mockUser: &models.User{UserID: "U1", AccountNumber: "URN1001", BalanceInPaise: 100000},
			mockErr:  nil,
			wantResp: &response.BalanceResponse{AccountNo: "URN1001", Balance: "1000.00"},
			wantErr:  nil,
		},
		{
			desc:     "AccountNo not found",
			account:  "URN9999",
			mockUser: nil,
			mockErr:  errors.New("user not found"),
			wantResp: nil,
			wantErr:  errors.New("user not found"),
		},
	}

	for i, tc := range testCases {
		mockRepo.EXPECT().GetUser(tc.account).Return(tc.mockUser, tc.mockErr)

		resp, err := svc.GetBalance(tc.account)

		if tc.wantErr != nil {
			assert.EqualError(t, err, tc.wantErr.Error(), "[%d] %s", i, tc.desc)
			assert.Nil(t, resp, "[%d] %s", i, tc.desc)
		} else {
			assert.NoError(t, err, "[%d] %s", i, tc.desc)
			assert.Equal(t, tc.wantResp.AccountNo, resp.AccountNo, "[%d] %s", i, tc.desc)
			assert.Equal(t, tc.wantResp.Balance, resp.Balance, "[%d] %s", i, tc.desc)
		}
	}
}

func TestTransferService_Transfer_BalanceUpdateErrors(t *testing.T) {
	testCases := []struct {
		desc              string
		req               request.TransferRequest
		mockUsers         map[string]*models.User
		mockGetUserErrors map[string]error
		mockDecError      error
		mockIncError      error
		wantResp          *response.TransferResponse
		wantErr           error
	}{
		{
			desc: "Error from DecrementUserBalance",
			req:  request.TransferRequest{From: "URN1001", To: "URN1002", AmountInPaise: 20000},
			mockUsers: map[string]*models.User{
				"URN1001": {UserID: "U1", AccountNumber: "URN1001", BalanceInPaise: 100000},
				"URN1002": {UserID: "U2", AccountNumber: "URN1002", BalanceInPaise: 50000},
			},
			mockGetUserErrors: map[string]error{"URN1001": nil, "URN1002": nil},
			mockDecError:      errors.New("failed to debit account"),
			mockIncError:      nil,
			wantResp:          nil,
			wantErr:           errors.New("failed to debit account"),
		},
		{
			desc: "Error from IncrementUserBalance",
			req:  request.TransferRequest{From: "URN1001", To: "URN1002", AmountInPaise: 20000},
			mockUsers: map[string]*models.User{
				"URN1001": {UserID: "U1", AccountNumber: "URN1001", BalanceInPaise: 100000},
				"URN1002": {UserID: "U2", AccountNumber: "URN1002", BalanceInPaise: 50000},
			},
			mockGetUserErrors: map[string]error{"URN1001": nil, "URN1002": nil},
			mockDecError:      nil,
			mockIncError:      errors.New("failed to credit account"),
			wantResp:          nil,
			wantErr:           errors.New("failed to credit account"),
		},
	}

	for i, tc := range testCases {
		mockRepo, svc := setupMockTransferService(t)
		mockRepo.EXPECT().GetUser(tc.req.From).Return(tc.mockUsers[tc.req.From], tc.mockGetUserErrors[tc.req.From]).AnyTimes()
		mockRepo.EXPECT().GetUser(tc.req.To).Return(tc.mockUsers[tc.req.To], tc.mockGetUserErrors[tc.req.To]).AnyTimes()

		mockRepo.EXPECT().DecrementUserBalance(tc.req.From, tc.req.AmountInPaise).Return(tc.mockDecError)
		if tc.mockDecError == nil {
			mockRepo.EXPECT().IncrementUserBalance(tc.req.To, tc.req.AmountInPaise).Return(tc.mockIncError)
		}

		resp, err := svc.Transfer(tc.req)

		if tc.wantErr != nil {
			assert.EqualError(t, err, tc.wantErr.Error(), "[%d] %s", i, tc.desc)
			assert.Nil(t, resp, "[%d] %s", i, tc.desc)
		} else {
			assert.NoError(t, err, "[%d] %s", i, tc.desc)
			assert.Equal(t, tc.wantResp.Message, resp.Message, "[%d] %s", i, tc.desc)
		}
	}
}
