package domain

import "time"

const (
	InvoiceStatusOpen   = "OPEN"
	InvoiceStatusClosed = "CLOSED"
)

type Invoice struct {
	ID        string        `json:"id"`
	Number    int64         `json:"number"`
	Status    string        `json:"status"`
	Items     []InvoiceItem `json:"items"`
	CreatedAt time.Time     `json:"createdAt"`
	UpdatedAt time.Time     `json:"updatedAt"`
	ClosedAt  *time.Time    `json:"closedAt,omitempty"`
}

type InvoiceItem struct {
	ID        string    `json:"id"`
	ProductID string    `json:"productId"`
	Quantity  int       `json:"quantity"`
	CreatedAt time.Time `json:"createdAt"`
}

type CreateInvoiceItemInput struct {
	ProductID string
	Quantity  int
}

type CreateInvoiceInput struct {
	Items []CreateInvoiceItemInput
}
type InvoiceSummary struct {
	ID        string     `json:"id"`
	Number    int64      `json:"number"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	ClosedAt  *time.Time `json:"closedAt,omitempty"`
}
