package transfer

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"payment-service/internal/dto/request"
	"payment-service/internal/logs"
	"payment-service/internal/services"
)

type TransferHandler struct {
	service services.ITransferService
}

func New(svc services.ITransferService) *TransferHandler {
	return &TransferHandler{service: svc}
}

func (h *TransferHandler) GetBalance(c *gin.Context) {
	account := c.Query("account") // changed from c.Param to c.Query
	if account == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing account parameter"})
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
	// 1) Binding Error -> 400
	if err := c.ShouldBindJSON(&reqDTO); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request format"})
		return
	}

	// 3) Only call service if everything is valid
	resp, err := h.service.Transfer(reqDTO)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	} else {
		c.JSON(http.StatusOK, resp)
	}
}
