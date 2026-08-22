package service

import (
	"context"
	"errors"
	"strings"

	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/stock-service/internal/domain"
	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/stock-service/internal/repository"
)

var (
	ErrOperationIDRequired    = errors.New("operation id is required")
	ErrStockItemsRequired     = errors.New("stock operation must contain at least one item")
	ErrStockProductIDRequired = errors.New("product id is required")
	ErrStockQuantityInvalid   = errors.New("quantity must be greater than zero")
	ErrDuplicateStockProduct  = errors.New("product cannot be repeated in the same stock operation")
)

type StockService struct {
	repository *repository.StockRepository
}

func NewStockService(repository *repository.StockRepository) *StockService {
	return &StockService{
		repository: repository,
	}
}

func (s *StockService) Commit(
	ctx context.Context,
	input domain.CommitStockInput,
) (*domain.CommitStockResult, error) {
	input.OperationID = strings.TrimSpace(input.OperationID)

	if input.OperationID == "" {
		return nil, ErrOperationIDRequired
	}

	if len(input.Items) == 0 {
		return nil, ErrStockItemsRequired
	}

	productIDs := make(map[string]struct{})

	for i := range input.Items {
		input.Items[i].ProductID = strings.TrimSpace(input.Items[i].ProductID)

		if input.Items[i].ProductID == "" {
			return nil, ErrStockProductIDRequired
		}

		if input.Items[i].Quantity <= 0 {
			return nil, ErrStockQuantityInvalid
		}

		if _, exists := productIDs[input.Items[i].ProductID]; exists {
			return nil, ErrDuplicateStockProduct
		}

		productIDs[input.Items[i].ProductID] = struct{}{}
	}

	return s.repository.Commit(ctx, input)
}
