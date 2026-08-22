package service

import (
	"context"
	"errors"
	"strings"

	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/stock-service/internal/domain"
	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/stock-service/internal/repository"
)

var (
	ErrProductCodeRequired        = errors.New("product code is required")
	ErrProductDescriptionRequired = errors.New("product description is required")
	ErrProductBalanceInvalid      = errors.New("product balance cannot be negative")
	ErrProductCodeAlreadyExists   = errors.New("product code already exists")
)

type ProductService struct {
	repository *repository.ProductRepository
}

func NewProductService(repository *repository.ProductRepository) *ProductService {
	return &ProductService{
		repository: repository,
	}
}

func (s *ProductService) Create(
	ctx context.Context,
	input domain.CreateProductInput,
) (*domain.Product, error) {
	input.Code = strings.TrimSpace(input.Code)
	input.Description = strings.TrimSpace(input.Description)

	if input.Code == "" {
		return nil, ErrProductCodeRequired
	}

	if input.Description == "" {
		return nil, ErrProductDescriptionRequired
	}

	if input.Balance < 0 {
		return nil, ErrProductBalanceInvalid
	}

	product, err := s.repository.Create(ctx, input)
	if err != nil {
		if errors.Is(err, repository.ErrProductCodeAlreadyExists) {
			return nil, ErrProductCodeAlreadyExists
		}

		return nil, err
	}

	return product, nil
}

func (s *ProductService) List(ctx context.Context) ([]domain.Product, error) {
	return s.repository.List(ctx)
}
