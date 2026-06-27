package bootstrap

import (
	"net/http"

	"github.com/gin-gonic/gin"
	authHandler "payment-service/internal/handlers/auth"
	transHandler "payment-service/internal/handlers/transfer"
	"payment-service/internal/logs"
	"payment-service/internal/middleware/auth"
	"payment-service/internal/models"
	userRepo "payment-service/internal/repositories/user"
	authService "payment-service/internal/services/auth"
	transService "payment-service/internal/services/transfer"
)

func InitializeApp() *gin.Engine {
	logger := logs.GetLogger()
	logger.Info("Initializing application components...")

	// Initialize repository with test data (keyed by AccountNumber).
	repo := userRepo.New([]models.User{
		{Name: "Alex", UserID: "U1", AccountNumber: "URN1001", BalanceInPaise: 100000},
		{Name: "Bob", UserID: "U2", AccountNumber: "URN1002", BalanceInPaise: 50000},
	})

	// Initialize services and handlers.
	transferSvc := transService.New(repo)
	transferHandler := transHandler.New(transferSvc)
	authSvc := authService.New(repo)
	authHandler := authHandler.New(authSvc)

	// Setup routes.
	router := gin.Default()
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.POST("/auth/login", authHandler.Login)

	protected := router.Group("/")
	protected.Use(auth.Middleware())
	protected.GET("/balance", transferHandler.GetBalance)
	protected.POST("/transfer", transferHandler.PostTransfer)

	logger.Info("Routes are set up.")
	return router
}
