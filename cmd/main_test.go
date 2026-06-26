package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"payment-service/internal/bootstrap"
	"payment-service/internal/dto/request"
	"payment-service/internal/dto/response"

	"github.com/stretchr/testify/assert"
)

func TestIntegration_GetBalance(t *testing.T) {
	router := bootstrap.InitializeApp()

	testCases := []struct {
		desc            string
		account         string
		expectedCode    int
		expectedUser    string
		expectedBalance float64
		expectedError   string
	}{
		{
			desc:            "Valid account - success",
			account:         "URN1001",
			expectedCode:    http.StatusOK,
			expectedUser:    "URN1001",
			expectedBalance: 1000.0, // Assuming initial balance is 100
		},
		{
			desc:          "Non-existent account",
			account:       "URN9999",
			expectedCode:  http.StatusNotFound,
			expectedError: "user not found",
		},
		{
			desc:          "Missing account parameter",
			account:       "",
			expectedCode:  http.StatusBadRequest,
			expectedError: "missing account parameter",
		},
	}

	for i, tc := range testCases {
		w := httptest.NewRecorder()
		if tc.account != "" {
			url := "/balance?account=" + tc.account
			req, _ := http.NewRequest("GET", url, nil)
			router.ServeHTTP(w, req)
		} else {
			req, _ := http.NewRequest("GET", "/balance", nil)
			router.ServeHTTP(w, req)
		}

		assert.Equal(t, tc.expectedCode, w.Code, "[%d] %s", i, tc.desc)

		if tc.expectedCode == http.StatusOK {
			var resp response.BalanceResponse
			err := json.Unmarshal(w.Body.Bytes(), &resp)
			assert.NoError(t, err, "[%d] %s", i, tc.desc)
			assert.Equal(t, tc.expectedUser, resp.AccountNo)
			assert.Equal(t, tc.expectedBalance, resp.Balance)
		} else {
			var errResp map[string]string
			err := json.Unmarshal(w.Body.Bytes(), &errResp)
			assert.NoError(t, err, "[%d] %s", i, tc.desc)
			assert.Equal(t, tc.expectedError, errResp["error"], "[%d] %s", i, tc.desc)
		}
	}
}

func TestIntegration_PostTransfer(t *testing.T) {
	testCases := []struct {
		desc            string
		req             request.TransferRequest
		expectedCode    int
		expectedMessage string
		expectedError   string
	}{
		{
			desc:            "Successful transfer",
			req:             request.TransferRequest{From: "URN1001", To: "URN1002", Amount: 50.0},
			expectedCode:    http.StatusOK,
			expectedMessage: "transfer successful",
		},
		{
			desc:          "Insufficient funds",
			req:           request.TransferRequest{From: "URN1001", To: "URN1002", Amount: 50000.0},
			expectedCode:  http.StatusBadRequest,
			expectedError: "insufficient funds",
		},
		{
			desc:          "Self-transfer error",
			req:           request.TransferRequest{From: "URN1001", To: "URN1001", Amount: 10.0},
			expectedCode:  http.StatusBadRequest,
			expectedError: "cannot transfer to the same user",
		},
		{
			desc:          "Negative transfer amount",
			req:           request.TransferRequest{From: "URN1001", To: "URN1002", Amount: -10.0},
			expectedCode:  http.StatusBadRequest,
			expectedError: "amount must be positive",
		},
		{
			desc:          "Non-existent sender account",
			req:           request.TransferRequest{From: "URN9999", To: "URN1002", Amount: 10.0},
			expectedCode:  http.StatusBadRequest,
			expectedError: "user not found",
		},
		{
			desc:          "Non-existent receiver account",
			req:           request.TransferRequest{From: "URN1001", To: "URN9999", Amount: 10.0},
			expectedCode:  http.StatusBadRequest,
			expectedError: "user not found",
		},
		{
			desc:          "Empty From account",
			req:           request.TransferRequest{From: "", To: "URN1002", Amount: 10.0},
			expectedCode:  http.StatusBadRequest,
			expectedError: "from and to account numbers cannot be empty",
		},
		{
			desc:          "Empty To account",
			req:           request.TransferRequest{From: "URN1001", To: "", Amount: 10.0},
			expectedCode:  http.StatusBadRequest,
			expectedError: "from and to account numbers cannot be empty",
		},
	}

	for i, tc := range testCases {
		router := bootstrap.InitializeApp() // Reinitialize router per test case if repo data is stateful

		body, err := json.Marshal(tc.req)
		assert.NoError(t, err, "[%d] %s", i, tc.desc)

		w := httptest.NewRecorder()
		req, err := http.NewRequest("POST", "/transfer", bytes.NewBuffer(body))
		assert.NoError(t, err, "[%d] %s", i, tc.desc)
		req.Header.Set("Content-Type", "application/json")

		router.ServeHTTP(w, req)

		assert.Equal(t, tc.expectedCode, w.Code, "[%d] %s", i, tc.desc)

		if tc.expectedCode == http.StatusOK {
			var resp response.TransferResponse
			err = json.Unmarshal(w.Body.Bytes(), &resp)
			assert.NoError(t, err, "[%d] %s", i, tc.desc)
			assert.Equal(t, tc.expectedMessage, resp.Message, "[%d] %s", i, tc.desc)
		} else {
			var errResp map[string]string
			err = json.Unmarshal(w.Body.Bytes(), &errResp)
			assert.NoError(t, err, "[%d] %s", i, tc.desc)
			assert.Equal(t, tc.expectedError, errResp["error"], "[%d] %s", i, tc.desc)
		}
	}
}
