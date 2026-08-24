package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/billing-service/internal/client"
	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/billing-service/internal/database"
	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/billing-service/internal/handler"
	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/billing-service/internal/middleware"
	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/billing-service/internal/repository"
	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/billing-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	_ = godotenv.Load("../../.env")

	ctx := context.Background()

	db, err := database.NewPostgresPool(ctx)
	if err != nil {
		slog.Error(
			"failed to initialize database",
			"error", err,
		)

		os.Exit(1)
	}

	defer db.Close()

	slog.Info(
		"database connection established",
		"service", "billing-service",
		"database", "billing_db",
	)

	stockServiceURL := os.Getenv("STOCK_SERVICE_URL")

	if stockServiceURL == "" {
		slog.Error("STOCK_SERVICE_URL is not configured")
		os.Exit(1)
	}

	stockClient := client.NewStockClient(stockServiceURL)

	invoiceRepository := repository.NewInvoiceRepository(db)

	invoiceService := service.NewInvoiceService(
		invoiceRepository,
		stockClient,
	)

	invoiceHandler := handler.NewInvoiceHandler(invoiceService)

	router := gin.New()

	router.Use(middleware.RequestID())
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	api := router.Group("/api")
	{
		api.POST("/invoices", invoiceHandler.Create)
		api.GET("/invoices", invoiceHandler.List)
		api.GET("/invoices/:id", invoiceHandler.GetByID)
		api.POST("/invoices/:id/issue", invoiceHandler.Issue)
	}

	router.GET("/health", func(c *gin.Context) {
		healthCtx, cancel := context.WithTimeout(
			c.Request.Context(),
			2*time.Second,
		)
		defer cancel()

		if err := db.Ping(healthCtx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":   "error",
				"service":  "billing-service",
				"database": "unavailable",
			})

			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"service":  "billing-service",
			"database": "connected",
		})
	})

	slog.Info(
		"starting server",
		"service", "billing-service",
		"port", "8082",
	)

	if err := router.Run(":8082"); err != nil {
		slog.Error(
			"failed to start server",
			"error", err,
		)

		os.Exit(1)
	}
}
