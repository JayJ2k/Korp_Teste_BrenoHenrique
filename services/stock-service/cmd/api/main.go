package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/stock-service/internal/middleware"
	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/stock-service/internal/database"
	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/stock-service/internal/handler"
	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/stock-service/internal/repository"
	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/stock-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Carrega o .env somente durante o desenvolvimento local.
	// No Docker Compose, as variáveis serão injetadas no container.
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
		"service", "stock-service",
		"database", "stock_db",
	)

	productRepository := repository.NewProductRepository(db)
	productService := service.NewProductService(productRepository)
	productHandler := handler.NewProductHandler(productService)

	stockRepository := repository.NewStockRepository(db)
	stockService := service.NewStockService(stockRepository)
	stockHandler := handler.NewStockHandler(stockService)

	router := gin.New()

	router.Use(middleware.RequestID())
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	api := router.Group("/api")
	{
		api.POST("/products", productHandler.Create)
		api.GET("/products", productHandler.List)
	}
	api.POST("/stock/commit", stockHandler.Commit)

	router.GET("/health", func(c *gin.Context) {
		healthCtx, cancel := context.WithTimeout(
			c.Request.Context(),
			2*time.Second,
		)
		defer cancel()

		if err := db.Ping(healthCtx); err != nil {
			slog.Error(
				"database health check failed",
				"error", err,
			)

			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":   "error",
				"service":  "stock-service",
				"database": "unavailable",
			})

			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"service":  "stock-service",
			"database": "connected",
		})
	})

	slog.Info(
		"starting server",
		"service", "stock-service",
		"port", "8081",
	)

	if err := router.Run(":8081"); err != nil {
		slog.Error(
			"failed to start server",
			"error", err,
		)

		os.Exit(1)
	}
}
