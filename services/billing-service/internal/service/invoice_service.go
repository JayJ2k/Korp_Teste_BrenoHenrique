package service

import (
	"context"
	"errors"
	"strings"

	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/billing-service/internal/client"
	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/billing-service/internal/domain"
	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/billing-service/internal/repository"
)

var (
	ErrInvoiceItemsRequired    = errors.New("invoice must contain at least one item")
	ErrProductIDRequired       = errors.New("product id is required")
	ErrItemQuantityInvalid     = errors.New("item quantity must be greater than zero")
	ErrDuplicateInvoiceProduct = errors.New("product cannot be repeated in the same invoice")
	ErrInvoiceAlreadyClosed    = errors.New("invoice is already closed")
)

type InvoiceService struct {
	repository  *repository.InvoiceRepository
	stockClient *client.StockClient
}

func NewInvoiceService(
	repository *repository.InvoiceRepository,
	stockClient *client.StockClient,
) *InvoiceService {
	return &InvoiceService{
		repository:  repository,
		stockClient: stockClient,
	}
}

func (s *InvoiceService) Create(
	ctx context.Context,
	input domain.CreateInvoiceInput,
) (*domain.Invoice, error) {
	if len(input.Items) == 0 {
		return nil, ErrInvoiceItemsRequired
	}

	productIDs := make(map[string]struct{})

	for i := range input.Items {
		input.Items[i].ProductID = strings.TrimSpace(input.Items[i].ProductID)

		if input.Items[i].ProductID == "" {
			return nil, ErrProductIDRequired
		}

		if input.Items[i].Quantity <= 0 {
			return nil, ErrItemQuantityInvalid
		}

		if _, exists := productIDs[input.Items[i].ProductID]; exists {
			return nil, ErrDuplicateInvoiceProduct
		}

		productIDs[input.Items[i].ProductID] = struct{}{}
	}

	return s.repository.Create(ctx, input)
}

func (s *InvoiceService) GetByID(
	ctx context.Context,
	id string,
) (*domain.Invoice, error) {
	return s.repository.GetByID(ctx, id)
}
func (s *InvoiceService) Issue(
	ctx context.Context,
	id string,
) (*domain.Invoice, error) {
	invoice, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if invoice.Status != domain.InvoiceStatusOpen {
		return nil, ErrInvoiceAlreadyClosed
	}

	items := make([]client.CommitStockItem, 0, len(invoice.Items))

	for _, item := range invoice.Items {
		items = append(items, client.CommitStockItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	operationID := "invoice:" + invoice.ID + ":issue"

	_, err = s.stockClient.Commit(
		ctx,
		client.CommitStockRequest{
			OperationID: operationID,
			Items:       items,
		},
	)

	if err != nil {
		return nil, err
	}

	return s.repository.Close(ctx, invoice.ID)
}
func (s *InvoiceService) List(
	ctx context.Context,
) ([]domain.InvoiceSummary, error) {
	return s.repository.List(ctx)
}
