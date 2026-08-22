package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

var (
	ErrStockUnavailable     = errors.New("stock service unavailable")
	ErrInsufficientStock    = errors.New("insufficient stock")
	ErrStockProductNotFound = errors.New("stock product not found")
)

type StockClient struct {
	baseURL    string
	httpClient *http.Client
}

type CommitStockItem struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

type CommitStockRequest struct {
	OperationID string            `json:"operationId"`
	Items       []CommitStockItem `json:"items"`
}

type CommitStockResponse struct {
	Status           string `json:"status"`
	OperationID      string `json:"operationId"`
	AlreadyProcessed bool   `json:"alreadyProcessed"`
}

func NewStockClient(baseURL string) *StockClient {
	return &StockClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 3 * time.Second,
		},
	}
}

func (c *StockClient) Commit(
	ctx context.Context,
	request CommitStockRequest,
) (*CommitStockResponse, error) {
	body, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal stock request: %w", err)
	}

	url := c.baseURL + "/api/stock/commit"

	httpRequest, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		url,
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create stock request: %w", err)
	}

	httpRequest.Header.Set("Content-Type", "application/json")

	response, err := c.httpClient.Do(httpRequest)
	if err != nil {
		return nil, ErrStockUnavailable
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read stock response: %w", err)
	}

	switch response.StatusCode {
	case http.StatusOK:
		var result CommitStockResponse

		if err := json.Unmarshal(responseBody, &result); err != nil {
			return nil, fmt.Errorf("failed to decode stock response: %w", err)
		}

		return &result, nil

	case http.StatusConflict:
		return nil, ErrInsufficientStock

	case http.StatusNotFound:
		return nil, ErrStockProductNotFound

	case http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout:
		return nil, ErrStockUnavailable

	default:
		return nil, fmt.Errorf(
			"unexpected stock service response: status=%d body=%s",
			response.StatusCode,
			string(responseBody),
		)
	}
}
