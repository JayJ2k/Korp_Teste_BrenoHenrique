package repository

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/stock-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrStockProductNotFound = errors.New("product not found")

type InsufficientStockError struct {
	ProductID string
	Available int
	Requested int
}

func (e *InsufficientStockError) Error() string {
	return "insufficient stock"
}

type StockRepository struct {
	db *pgxpool.Pool
}

func NewStockRepository(db *pgxpool.Pool) *StockRepository {
	return &StockRepository{
		db: db,
	}
}

func (r *StockRepository) Commit(
	ctx context.Context,
	input domain.CommitStockInput,
) (*domain.CommitStockResult, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin stock transaction: %w", err)
	}

	defer tx.Rollback(ctx)

	var operationRecordID string

	err = tx.QueryRow(
		ctx,
		`
		INSERT INTO stock_operations (operation_id)
		VALUES ($1)
		ON CONFLICT (operation_id) DO NOTHING
		RETURNING id::text
		`,
		input.OperationID,
	).Scan(&operationRecordID)

	if errors.Is(err, pgx.ErrNoRows) {
		return &domain.CommitStockResult{
			OperationID:      input.OperationID,
			AlreadyProcessed: true,
		}, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to register stock operation: %w", err)
	}

	items := append([]domain.StockCommitItemInput(nil), input.Items...)

	sort.Slice(items, func(i, j int) bool {
		return items[i].ProductID < items[j].ProductID
	})

	// Primeiro bloqueamos e validamos TODOS os produtos.
	for _, item := range items {
		var balance int

		err := tx.QueryRow(
			ctx,
			`
			SELECT balance
			FROM products
			WHERE id = $1
			FOR UPDATE
			`,
			item.ProductID,
		).Scan(&balance)

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrStockProductNotFound
		}

		if err != nil {
			return nil, fmt.Errorf("failed to lock product: %w", err)
		}

		if balance < item.Quantity {
			return nil, &InsufficientStockError{
				ProductID: item.ProductID,
				Available: balance,
				Requested: item.Quantity,
			}
		}
	}

	// Somente depois de validar tudo fazemos as baixas.
	for _, item := range items {
		_, err := tx.Exec(
			ctx,
			`
			UPDATE products
			SET
				balance = balance - $2,
				updated_at = NOW()
			WHERE id = $1
			`,
			item.ProductID,
			item.Quantity,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to update product balance: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit stock transaction: %w", err)
	}

	return &domain.CommitStockResult{
		OperationID:      input.OperationID,
		AlreadyProcessed: false,
	}, nil
}
