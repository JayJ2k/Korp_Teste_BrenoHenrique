package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/billing-service/internal/client"
	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/billing-service/internal/domain"
	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/billing-service/internal/service"
	"github.com/gin-gonic/gin"
)

type InvoiceHandler struct {
	service *service.InvoiceService
}

type createInvoiceRequest struct {
	Items []createInvoiceItemRequest `json:"items"`
}

type createInvoiceItemRequest struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

func NewInvoiceHandler(service *service.InvoiceService) *InvoiceHandler {
	return &InvoiceHandler{
		service: service,
	}
}

func (h *InvoiceHandler) Create(c *gin.Context) {
	var request createInvoiceRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	items := make([]domain.CreateInvoiceItemInput, 0, len(request.Items))

	for _, item := range request.Items {
		items = append(items, domain.CreateInvoiceItemInput{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	invoice, err := h.service.Create(
		c.Request.Context(),
		domain.CreateInvoiceInput{
			Items: items,
		},
	)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvoiceItemsRequired),
			errors.Is(err, service.ErrProductIDRequired),
			errors.Is(err, service.ErrItemQuantityInvalid),
			errors.Is(err, service.ErrDuplicateInvoiceProduct):

			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

		default:
			slog.Error(
				"failed to create invoice",
				"request_id", c.GetString("request_id"),
				"error", err,
			)

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to create invoice",
			})
		}

		return
	}

	slog.Info(
		"invoice created",
		"request_id", c.GetString("request_id"),
		"invoice_id", invoice.ID,
		"invoice_number", invoice.Number,
	)

	c.JSON(http.StatusCreated, invoice)
}

func (h *InvoiceHandler) GetByID(c *gin.Context) {
	invoice, err := h.service.GetByID(
		c.Request.Context(),
		c.Param("id"),
	)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "invoice not found",
		})
		return
	}

	c.JSON(http.StatusOK, invoice)
}

func (h *InvoiceHandler) Issue(c *gin.Context) {
	invoiceID := c.Param("id")
	requestID := c.GetString("request_id")

	slog.Info(
		"issuing invoice",
		"request_id", requestID,
		"invoice_id", invoiceID,
	)

	invoice, err := h.service.Issue(
		c.Request.Context(),
		invoiceID,
	)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvoiceAlreadyClosed):
			slog.Warn(
				"invoice already closed",
				"request_id", requestID,
				"invoice_id", invoiceID,
			)

			c.JSON(http.StatusConflict, gin.H{
				"error": err.Error(),
			})

		case errors.Is(err, client.ErrInsufficientStock):
			slog.Warn(
				"insufficient stock to issue invoice",
				"request_id", requestID,
				"invoice_id", invoiceID,
			)

			c.JSON(http.StatusConflict, gin.H{
				"error": "insufficient stock to issue invoice",
			})

		case errors.Is(err, client.ErrStockProductNotFound):
			slog.Warn(
				"product not found in stock service",
				"request_id", requestID,
				"invoice_id", invoiceID,
			)

			c.JSON(http.StatusNotFound, gin.H{
				"error": "product not found in stock service",
			})

		case errors.Is(err, client.ErrStockUnavailable):
			slog.Error(
				"stock service unavailable while issuing invoice",
				"request_id", requestID,
				"invoice_id", invoiceID,
			)

			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": "stock service is temporarily unavailable",
			})

		default:
			slog.Error(
				"failed to issue invoice",
				"request_id", requestID,
				"invoice_id", invoiceID,
				"error", err,
			)

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to issue invoice",
			})
		}

		return
	}

	slog.Info(
		"invoice issued",
		"request_id", requestID,
		"invoice_id", invoice.ID,
		"invoice_number", invoice.Number,
		"status", invoice.Status,
	)

	c.JSON(http.StatusOK, invoice)
}
func (h *InvoiceHandler) List(c *gin.Context) {
	invoices, err := h.service.List(c.Request.Context())
	if err != nil {
		slog.Error(
			"failed to list invoices",
			"request_id", c.GetString("request_id"),
			"error", err,
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to list invoices",
		})
		return
	}

	c.JSON(http.StatusOK, invoices)
}
