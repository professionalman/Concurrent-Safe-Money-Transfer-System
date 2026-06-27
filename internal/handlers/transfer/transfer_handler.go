package transfer

import (
	"net/http"
	"payment-service/internal/dto/request"
	"payment-service/internal/logs"
	"payment-service/internal/middleware/auth"
	"payment-service/internal/services"

	"github.com/gin-gonic/gin"
)

type TransferHandler struct {
	service services.ITransferService
}

func New(svc services.ITransferService) *TransferHandler {
	return &TransferHandler{service: svc}
}

func (h *TransferHandler) GetBalance(c *gin.Context) {
	account := c.Query("account")
	if account == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing account parameter"})
		return
	}
	if !ownsAccount(c, account) {
		return
	}

	resp, err := h.service.GetBalance(account)
	if err != nil {
		logs.GetLogger().Error("AccountNo not found: ", account)
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *TransferHandler) PostTransfer(c *gin.Context) {
	var reqDTO request.TransferRequest
	if err := c.ShouldBindJSON(&reqDTO); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request format"})
		return
	}
	if !ownsAccount(c, reqDTO.From) {
		return
	}

	resp, err := h.service.Transfer(reqDTO)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func ownsAccount(c *gin.Context, account string) bool {
	authenticatedAccount, exists := c.Get(auth.AuthenticatedAccountNumberKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return false
	}
	if authenticatedAccount != account {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return false
	}
	return true
}
