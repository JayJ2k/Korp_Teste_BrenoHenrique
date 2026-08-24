package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/stock-service/internal/domain"
	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/stock-service/internal/repository"
	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/stock-service/internal/service"
	"github.com/gin-gonic/gin"
)

type StockHandler struct {
	service *service.StockService
}

type commitStockRequest struct {
	OperationID string                   `json:"operationId"`
	Items       []commitStockItemRequest `json:"items"`
}

type commitStockItemRequest struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

func NewStockHandler(service *service.StockService) *StockHandler {
	return &StockHandler{
		service: service,
	}
}

func (h *StockHandler) Commit(c *gin.Context) {
	var request commitStockRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	items := make([]domain.StockCommitItemInput, 0, len(request.Items))

	for _, item := range request.Items {
		items = append(items, domain.StockCommitItemInput{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	result, err := h.service.Commit(
		c.Request.Context(),
		domain.CommitStockInput{
			OperationID: request.OperationID,
			Items:       items,
		},
	)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrOperationIDRequired),
			errors.Is(err, service.ErrStockItemsRequired),
			errors.Is(err, service.ErrStockProductIDRequired),
			errors.Is(err, service.ErrStockQuantityInvalid),
			errors.Is(err, service.ErrDuplicateStockProduct):

			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

		case errors.Is(err, repository.ErrStockProductNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"error": err.Error(),
			})

		default:
			var insufficientStock *repository.InsufficientStockError

			if errors.As(err, &insufficientStock) {
				c.JSON(http.StatusConflict, gin.H{
					"error":     "insufficient stock",
					"productId": insufficientStock.ProductID,
					"available": insufficientStock.Available,
					"requested": insufficientStock.Requested,
				})
				return
			}

			slog.Error(
				"failed to commit stock",
				"request_id", c.GetString("request_id"),
				"error", err,
				"operation_id", request.OperationID,
			)

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to commit stock",
			})
		}

		return
	}

	slog.Info(
		"stock operation completed",
		"request_id", c.GetString("request_id"),
		"operation_id", result.OperationID,
		"already_processed", result.AlreadyProcessed,
	)

	c.JSON(http.StatusOK, gin.H{
		"status":           "committed",
		"operationId":      result.OperationID,
		"alreadyProcessed": result.AlreadyProcessed,
	})
}
