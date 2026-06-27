package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"payment-service/internal/bootstrap"
	"payment-service/internal/dto/request"
	"payment-service/internal/dto/response"
	"payment-service/internal/jwtutil"

	"github.com/stretchr/testify/assert"
)

func TestIntegration_Health(t *testing.T) {
	router := bootstrap.InitializeApp()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "ok", resp["status"])
}

func TestIntegration_Login(t *testing.T) {
	router := bootstrap.InitializeApp()

	testCases := []struct {
		desc         string
		body         string
		expectedCode int
	}{
		{"valid user", `{"user_id":"U1"}`, http.StatusOK},
		{"invalid user", `{"user_id":"BAD"}`, http.StatusUnauthorized},
		{"missing user_id", `{}`, http.StatusBadRequest},
	}

	for _, tc := range testCases {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/auth/login", bytes.NewBuffer([]byte(tc.body)))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, tc.expectedCode, w.Code, tc.desc)
		if tc.expectedCode == http.StatusOK {
			var resp response.LoginResponse
			err := json.Unmarshal(w.Body.Bytes(), &resp)
			assert.NoError(t, err)
			assert.NotEmpty(t, resp.Token)
		}
	}
}

func TestIntegration_ProtectedRoutesRequireValidToken(t *testing.T) {
	router := bootstrap.InitializeApp()

	testCases := []struct {
		desc   string
		method string
		path   string
		body   string
	}{
		{"balance without token", "GET", "/balance?account=URN1001", ""},
		{"transfer without token", "POST", "/transfer", `{"from":"URN1001","to":"URN1002","amount_in_paise":100}`},
	}

	for _, tc := range testCases {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(tc.method, tc.path, bytes.NewBuffer([]byte(tc.body)))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code, tc.desc)
	}

	invalidReq, _ := http.NewRequest("GET", "/balance?account=URN1001", nil)
	invalidReq.Header.Set("Authorization", "Bearer invalid-token")
	invalidRecorder := httptest.NewRecorder()
	router.ServeHTTP(invalidRecorder, invalidReq)
	assert.Equal(t, http.StatusUnauthorized, invalidRecorder.Code)

	expiredToken, err := jwtutil.GenerateToken(jwtutil.SecretFromEnv(), "U1", "URN1001", time.Now().Add(-time.Minute))
	assert.NoError(t, err)
	expiredReq, _ := http.NewRequest("GET", "/balance?account=URN1001", nil)
	expiredReq.Header.Set("Authorization", "Bearer "+expiredToken)
	expiredRecorder := httptest.NewRecorder()
	router.ServeHTTP(expiredRecorder, expiredReq)
	assert.Equal(t, http.StatusUnauthorized, expiredRecorder.Code)
}

func TestIntegration_GetBalance(t *testing.T) {
	router := bootstrap.InitializeApp()
	token := loginAndGetToken(t, router, "U1")

	testCases := []struct {
		desc            string
		account         string
		expectedCode    int
		expectedUser    string
		expectedBalance string
		expectedError   string
	}{
		{
			desc:            "Valid account - success",
			account:         "URN1001",
			expectedCode:    http.StatusOK,
			expectedUser:    "URN1001",
			expectedBalance: "1000.00",
		},
		{
			desc:          "Different owned account forbidden",
			account:       "URN1002",
			expectedCode:  http.StatusForbidden,
			expectedError: "forbidden",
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
		path := "/balance"
		if tc.account != "" {
			path += "?account=" + tc.account
		}
		req, _ := http.NewRequest("GET", path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		router.ServeHTTP(w, req)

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
			req:             request.TransferRequest{From: "URN1001", To: "URN1002", AmountInPaise: 5000},
			expectedCode:    http.StatusOK,
			expectedMessage: "transfer successful",
		},
		{
			desc:          "Transfer from another account forbidden",
			req:           request.TransferRequest{From: "URN1002", To: "URN1001", AmountInPaise: 1000},
			expectedCode:  http.StatusForbidden,
			expectedError: "forbidden",
		},
		{
			desc:          "Insufficient funds",
			req:           request.TransferRequest{From: "URN1001", To: "URN1002", AmountInPaise: 5000000},
			expectedCode:  http.StatusBadRequest,
			expectedError: "insufficient funds",
		},
		{
			desc:          "Self-transfer error",
			req:           request.TransferRequest{From: "URN1001", To: "URN1001", AmountInPaise: 1000},
			expectedCode:  http.StatusBadRequest,
			expectedError: "cannot transfer to the same user",
		},
		{
			desc:          "Negative transfer amount",
			req:           request.TransferRequest{From: "URN1001", To: "URN1002", AmountInPaise: -1000},
			expectedCode:  http.StatusBadRequest,
			expectedError: "invalid request format",
		},
		{
			desc:          "Non-existent receiver account",
			req:           request.TransferRequest{From: "URN1001", To: "URN9999", AmountInPaise: 1000},
			expectedCode:  http.StatusBadRequest,
			expectedError: "user not found",
		},
		{
			desc:          "Empty From account",
			req:           request.TransferRequest{From: "", To: "URN1002", AmountInPaise: 1000},
			expectedCode:  http.StatusForbidden,
			expectedError: "forbidden",
		},
		{
			desc:          "Empty To account",
			req:           request.TransferRequest{From: "URN1001", To: "", AmountInPaise: 1000},
			expectedCode:  http.StatusBadRequest,
			expectedError: "from and to account numbers cannot be empty",
		},
	}

	for i, tc := range testCases {
		router := bootstrap.InitializeApp()
		token := loginAndGetToken(t, router, "U1")

		body, err := json.Marshal(tc.req)
		assert.NoError(t, err, "[%d] %s", i, tc.desc)

		w := httptest.NewRecorder()
		req, err := http.NewRequest("POST", "/transfer", bytes.NewBuffer(body))
		assert.NoError(t, err, "[%d] %s", i, tc.desc)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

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

func loginAndGetToken(t *testing.T, router http.Handler, userID string) string {
	t.Helper()

	body := []byte(`{"user_id":"` + userID + `"}`)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp response.LoginResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.NotEmpty(t, resp.Token)
	return resp.Token
}
