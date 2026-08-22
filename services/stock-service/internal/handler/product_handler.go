package handler

import (
	"errors"
	"net/http"

	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/stock-service/internal/domain"
	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/stock-service/internal/service"
	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	service *service.ProductService
}

type createProductRequest struct {
	Code        string `json:"code"`
	Description string `json:"description"`
	Balance     *int   `json:"balance"`
}

func NewProductHandler(service *service.ProductService) *ProductHandler {
	return &ProductHandler{
		service: service,
	}
}

func (h *ProductHandler) Create(c *gin.Context) {
	var request createProductRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	if request.Balance == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "balance is required",
		})
		return
	}

	product, err := h.service.Create(
		c.Request.Context(),
		domain.CreateProductInput{
			Code:        request.Code,
			Description: request.Description,
			Balance:     *request.Balance,
		},
	)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrProductCodeRequired):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

		case errors.Is(err, service.ErrProductDescriptionRequired):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

		case errors.Is(err, service.ErrProductBalanceInvalid):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

		case errors.Is(err, service.ErrProductCodeAlreadyExists):
			c.JSON(http.StatusConflict, gin.H{
				"error": err.Error(),
			})

		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to create product",
			})
		}

		return
	}

	c.JSON(http.StatusCreated, product)
}

func (h *ProductHandler) List(c *gin.Context) {
	products, err := h.service.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to list products",
		})
		return
	}

	c.JSON(http.StatusOK, products)
}
