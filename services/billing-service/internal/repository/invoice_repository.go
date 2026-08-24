package repository

import (
	"context"
	"fmt"

	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/billing-service/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type InvoiceRepository struct {
	db *pgxpool.Pool
}

func NewInvoiceRepository(db *pgxpool.Pool) *InvoiceRepository {
	return &InvoiceRepository{
		db: db,
	}
}

func (r *InvoiceRepository) Create(
	ctx context.Context,
	input domain.CreateInvoiceInput,
) (*domain.Invoice, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer tx.Rollback(ctx)

	var invoice domain.Invoice

	err = tx.QueryRow(
		ctx,
		`
		INSERT INTO invoices DEFAULT VALUES
		RETURNING
			id::text,
			number,
			status,
			created_at,
			updated_at,
			closed_at
		`,
	).Scan(
		&invoice.ID,
		&invoice.Number,
		&invoice.Status,
		&invoice.CreatedAt,
		&invoice.UpdatedAt,
		&invoice.ClosedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create invoice: %w", err)
	}

	invoice.Items = make([]domain.InvoiceItem, 0, len(input.Items))

	for _, itemInput := range input.Items {
		var item domain.InvoiceItem

		err = tx.QueryRow(
			ctx,
			`
			INSERT INTO invoice_items (
				invoice_id,
				product_id,
				quantity
			)
			VALUES ($1, $2, $3)
			RETURNING
				id::text,
				product_id::text,
				quantity,
				created_at
			`,
			invoice.ID,
			itemInput.ProductID,
			itemInput.Quantity,
		).Scan(
			&item.ID,
			&item.ProductID,
			&item.Quantity,
			&item.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to create invoice item: %w", err)
		}

		invoice.Items = append(invoice.Items, item)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit invoice transaction: %w", err)
	}

	return &invoice, nil
}

func (r *InvoiceRepository) GetByID(
	ctx context.Context,
	id string,
) (*domain.Invoice, error) {
	var invoice domain.Invoice

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id::text,
			number,
			status,
			created_at,
			updated_at,
			closed_at
		FROM invoices
		WHERE id = $1
		`,
		id,
	).Scan(
		&invoice.ID,
		&invoice.Number,
		&invoice.Status,
		&invoice.CreatedAt,
		&invoice.UpdatedAt,
		&invoice.ClosedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get invoice: %w", err)
	}

	rows, err := r.db.Query(
		ctx,
		`
		SELECT
			id::text,
			product_id::text,
			quantity,
			created_at
		FROM invoice_items
		WHERE invoice_id = $1
		ORDER BY created_at
		`,
		id,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get invoice items: %w", err)
	}

	defer rows.Close()

	invoice.Items = make([]domain.InvoiceItem, 0)

	for rows.Next() {
		var item domain.InvoiceItem

		if err := rows.Scan(
			&item.ID,
			&item.ProductID,
			&item.Quantity,
			&item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan invoice item: %w", err)
		}

		invoice.Items = append(invoice.Items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed while reading invoice items: %w", err)
	}

	return &invoice, nil
}
func (r *InvoiceRepository) Close(
	ctx context.Context,
	id string,
) (*domain.Invoice, error) {
	var invoice domain.Invoice

	err := r.db.QueryRow(
		ctx,
		`
		UPDATE invoices
		SET
			status = 'CLOSED',
			closed_at = NOW(),
			updated_at = NOW()
		WHERE id = $1
		  AND status = 'OPEN'
		RETURNING
			id::text,
			number,
			status,
			created_at,
			updated_at,
			closed_at
		`,
		id,
	).Scan(
		&invoice.ID,
		&invoice.Number,
		&invoice.Status,
		&invoice.CreatedAt,
		&invoice.UpdatedAt,
		&invoice.ClosedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to close invoice: %w", err)
	}

	rows, err := r.db.Query(
		ctx,
		`
		SELECT
			id::text,
			product_id::text,
			quantity,
			created_at
		FROM invoice_items
		WHERE invoice_id = $1
		ORDER BY created_at
		`,
		id,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get invoice items: %w", err)
	}

	defer rows.Close()

	invoice.Items = make([]domain.InvoiceItem, 0)

	for rows.Next() {
		var item domain.InvoiceItem

		if err := rows.Scan(
			&item.ID,
			&item.ProductID,
			&item.Quantity,
			&item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan invoice item: %w", err)
		}

		invoice.Items = append(invoice.Items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed while reading invoice items: %w", err)
	}

	return &invoice, nil
}
func (r *InvoiceRepository) List(
	ctx context.Context,
) ([]domain.InvoiceSummary, error) {
	rows, err := r.db.Query(
		ctx,
		`
		SELECT
			id::text,
			number,
			status,
			created_at,
			updated_at,
			closed_at
		FROM invoices
		ORDER BY number DESC
		`,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list invoices: %w", err)
	}

	defer rows.Close()

	invoices := make([]domain.InvoiceSummary, 0)

	for rows.Next() {
		var invoice domain.InvoiceSummary

		if err := rows.Scan(
			&invoice.ID,
			&invoice.Number,
			&invoice.Status,
			&invoice.CreatedAt,
			&invoice.UpdatedAt,
			&invoice.ClosedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan invoice: %w", err)
		}

		invoices = append(invoices, invoice)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed while reading invoices: %w", err)
	}

	return invoices, nil
}
