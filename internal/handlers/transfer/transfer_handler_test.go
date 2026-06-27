package transfer

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"payment-service/internal/dto/request"
	"payment-service/internal/middleware/auth"
	"testing"

	"payment-service/internal/dto/response"
	"payment-service/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

// setupHandlerTest initializes the mock service, the handler, and the Gin router.
func setupHandlerTest(t *testing.T) (*services.MockITransferService, *TransferHandler, *gin.Engine) {
	ctrl := gomock.NewController(t)
	mockSvc := services.NewMockITransferService(ctrl)
	handler := New(mockSvc)
	router := gin.Default()
	router.Use(func(c *gin.Context) {
		c.Set(auth.AuthenticatedUserIDKey, "U1")
		c.Set(auth.AuthenticatedAccountNumberKey, "URN1001")
		c.Next()
	})
	router.GET("/balance", handler.GetBalance)
	router.POST("/transfer", handler.PostTransfer)
	return mockSvc, handler, router
}

func TestHandler_GetBalance_TableDriven(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testCases := []struct {
		desc         string
		account      string
		expectedCode int
		mockResp     *response.BalanceResponse
		mockErr      error
	}{
		{
			desc:         "Valid account returns balance",
			account:      "URN1001",
			expectedCode: http.StatusOK,
			mockResp:     &response.BalanceResponse{AccountNo: "URN1001", Balance: "1000.00"},
			mockErr:      nil,
		},
		{
			desc:         "Invalid account returns error",
			account:      "URN1001",
			expectedCode: http.StatusNotFound,
			mockResp:     nil,
			mockErr:      errors.New("user not found"),
		},
		{
			desc:         "Missing account parameter => 400",
			account:      "",
			expectedCode: http.StatusBadRequest,
			mockResp:     nil,
			mockErr:      nil,
		},
	}

	for i, tc := range testCases {
		mockSvc, _, router := setupHandlerTest(t)

		if tc.account != "" {
			mockSvc.EXPECT().GetBalance(tc.account).Return(tc.mockResp, tc.mockErr).Times(1)
		}

		w := httptest.NewRecorder()
		url := "/balance"
		if tc.account != "" {
			url += "?account=" + tc.account
		}

		req, err := http.NewRequest("GET", url, nil)
		assert.NoError(t, err, "[%d] %s", i, tc.desc)

		router.ServeHTTP(w, req)
		assert.Equal(t, tc.expectedCode, w.Code, "[%d] %s", i, tc.desc)

		if tc.expectedCode == http.StatusOK {
			var resp response.BalanceResponse
			err = json.Unmarshal(w.Body.Bytes(), &resp)
			assert.NoError(t, err, "[%d] %s", i, tc.desc)
			assert.Equal(t, tc.mockResp.AccountNo, resp.AccountNo, "[%d] %s", i, tc.desc)
			assert.Equal(t, tc.mockResp.Balance, resp.Balance, "[%d] %s", i, tc.desc)
		} else {
			var errResp map[string]interface{}
			err = json.Unmarshal(w.Body.Bytes(), &errResp)
			assert.NoError(t, err, "[%d] %s", i, tc.desc)
			_, exists := errResp["error"]
			assert.True(t, exists, "[%d] %s", i, tc.desc)
		}
	}
}

func TestHandler_GetBalance_ForbiddenForDifferentAccount(t *testing.T) {
	_, _, router := setupHandlerTest(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/balance?account=URN1002", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestHandler_PostTransfer_TableDriven(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testCases := []struct {
		desc         string
		reqBody      string
		expectedCode int
		mockResp     *response.TransferResponse
		mockErr      error
	}{
		{
			desc:         "Successful transfer",
			reqBody:      `{"from":"URN1001","to":"URN1002","amount_in_paise":10000}`,
			expectedCode: http.StatusOK,
			mockResp:     &response.TransferResponse{Message: "transfer successful"},
			mockErr:      nil,
		},
		{
			desc:         "Service returns an error (insufficient funds)",
			reqBody:      `{"from":"URN1001","to":"URN1002","amount_in_paise":500000}`,
			expectedCode: http.StatusBadRequest,
			mockResp:     nil,
			mockErr:      errors.New("insufficient funds"),
		},
		{
			desc:         "Invalid JSON payload",
			reqBody:      `INVALID_JSON`,
			expectedCode: http.StatusBadRequest,
			mockResp:     nil,
			mockErr:      nil,
		},
		{
			desc:         "Missing amount_in_paise",
			reqBody:      `{"from":"URN1001","to":"URN1002"}`,
			expectedCode: http.StatusBadRequest,
			mockResp:     nil,
			mockErr:      nil,
		},
	}

	for i, tc := range testCases {
		mockSvc, _, router := setupHandlerTest(t)

		w := httptest.NewRecorder()
		req, err := http.NewRequest("POST", "/transfer", bytes.NewBuffer([]byte(tc.reqBody)))
		assert.NoError(t, err, "[%d] %s", i, tc.desc)
		req.Header.Set("Content-Type", "application/json")

		var validReq request.TransferRequest
		jsonErr := json.Unmarshal([]byte(tc.reqBody), &validReq)
		isValidJSON := jsonErr == nil
		hasRequiredFields := validReq.From != "" && validReq.To != "" && validReq.AmountInPaise > 0

		if isValidJSON && hasRequiredFields {
			mockSvc.EXPECT().
				Transfer(validReq).
				Return(tc.mockResp, tc.mockErr).
				Times(1)
		}

		router.ServeHTTP(w, req)
		assert.Equal(t, tc.expectedCode, w.Code, "[%d] %s", i, tc.desc)

		if tc.expectedCode == http.StatusOK {
			var resp response.TransferResponse
			err = json.Unmarshal(w.Body.Bytes(), &resp)
			assert.NoError(t, err, "[%d] %s", i, tc.desc)
			assert.Equal(t, tc.mockResp.Message, resp.Message, "[%d] %s", i, tc.desc)
		} else {
			var errResp map[string]interface{}
			err = json.Unmarshal(w.Body.Bytes(), &errResp)
			assert.NoError(t, err, "[%d] %s", i, tc.desc)
			_, exists := errResp["error"]
			assert.True(t, exists, "[%d] %s", i, tc.desc)
		}
	}
}

func TestHandler_PostTransfer_ForbiddenForDifferentFromAccount(t *testing.T) {
	_, _, router := setupHandlerTest(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/transfer", bytes.NewBuffer([]byte(`{"from":"URN1002","to":"URN1001","amount_in_paise":100}`)))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}
