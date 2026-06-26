package bootstrap

import (
	"github.com/gin-gonic/gin"
	transHandler "payment-service/internal/handlers/transfer"
	"payment-service/internal/logs"
	"payment-service/internal/models"
	userRepo "payment-service/internal/repositories/user"
	transService "payment-service/internal/services/transfer"
)

func InitializeApp() *gin.Engine {
	logger := logs.GetLogger()
	logger.Info("Initializing application components...")

	// Initialize repository with test data (keyed by AccountNumber).
	repo := userRepo.New([]models.User{
		{Name: "Alex", UserID: "U1", AccountNumber: "URN1001", Balance: 1000.0},
		{Name: "Bob", UserID: "U2", AccountNumber: "URN1002", Balance: 500.0},
	})

	// Initialize service and handler.
	svc := transService.New(repo)
	handler := transHandler.New(svc)

	// Setup routes.
	router := gin.Default()
	router.GET("/balance", handler.GetBalance)
	router.POST("/transfer", handler.PostTransfer)

	logger.Info("Routes are set up.")
	return router
}
