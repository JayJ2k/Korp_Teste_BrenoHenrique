package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/stock-service/internal/domain"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrProductCodeAlreadyExists = errors.New("product code already exists")

type ProductRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{
		db: db,
	}
}

func (r *ProductRepository) Create(
	ctx context.Context,
	input domain.CreateProductInput,
) (*domain.Product, error) {
	query := `
		INSERT INTO products (
			code,
			description,
			balance
		)
		VALUES ($1, $2, $3)
		RETURNING
			id::text,
			code,
			description,
			balance,
			created_at,
			updated_at
	`

	var product domain.Product

	err := r.db.QueryRow(
		ctx,
		query,
		input.Code,
		input.Description,
		input.Balance,
	).Scan(
		&product.ID,
		&product.Code,
		&product.Description,
		&product.Balance,
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrProductCodeAlreadyExists
		}

		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	return &product, nil
}

func (r *ProductRepository) List(ctx context.Context) ([]domain.Product, error) {
	query := `
		SELECT
			id::text,
			code,
			description,
			balance,
			created_at,
			updated_at
		FROM products
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query products: %w", err)
	}

	defer rows.Close()

	products := make([]domain.Product, 0)

	for rows.Next() {
		var product domain.Product

		if err := rows.Scan(
			&product.ID,
			&product.Code,
			&product.Description,
			&product.Balance,
			&product.CreatedAt,
			&product.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}

		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed while reading products: %w", err)
	}

	return products, nil
}
