package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/JayJ2k/Korp_Teste_BrenoHenrique/services/billing-service/internal/middleware"
)

var (
	ErrStockUnavailable     = errors.New("stock service unavailable")
	ErrInsufficientStock    = errors.New("insufficient stock")
	ErrStockProductNotFound = errors.New("stock product not found")
)

const (
	maxAttempts = 2
	retryDelay  = 300 * time.Millisecond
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
	requestID := middleware.RequestIDFromContext(ctx)

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		result, retry, err := c.commitAttempt(ctx, request)

		if err == nil {
			return result, nil
		}

		if !retry {
			return nil, err
		}

		slog.Warn(
			"stock service request failed, retrying",
			"request_id", requestID,
			"operation_id", request.OperationID,
			"attempt", attempt,
			"max_attempts", maxAttempts,
			"error", err,
		)

		if attempt == maxAttempts {
			return nil, ErrStockUnavailable
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()

		case <-time.After(retryDelay):
		}
	}

	return nil, ErrStockUnavailable
}

func (c *StockClient) commitAttempt(
	ctx context.Context,
	request CommitStockRequest,
) (*CommitStockResponse, bool, error) {
	body, err := json.Marshal(request)
	if err != nil {
		return nil, false, fmt.Errorf(
			"failed to marshal stock request: %w",
			err,
		)
	}

	url := c.baseURL + "/api/stock/commit"

	httpRequest, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		url,
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, false, fmt.Errorf(
			"failed to create stock request: %w",
			err,
		)
	}

	httpRequest.Header.Set("Content-Type", "application/json")

	requestID := middleware.RequestIDFromContext(ctx)

	if requestID != "" {
		httpRequest.Header.Set(
			middleware.HeaderRequestID,
			requestID,
		)
	}

	response, err := c.httpClient.Do(httpRequest)
	if err != nil {
		return nil, true, ErrStockUnavailable
	}

	defer response.Body.Close()

	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, false, fmt.Errorf(
			"failed to read stock response: %w",
			err,
		)
	}

	switch response.StatusCode {
	case http.StatusOK:
		var result CommitStockResponse

		if err := json.Unmarshal(responseBody, &result); err != nil {
			return nil, false, fmt.Errorf(
				"failed to decode stock response: %w",
				err,
			)
		}

		return &result, false, nil

	case http.StatusConflict:
		return nil, false, ErrInsufficientStock

	case http.StatusNotFound:
		return nil, false, ErrStockProductNotFound

	case http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout:

		return nil, true, ErrStockUnavailable

	default:
		return nil, false, fmt.Errorf(
			"unexpected stock service response: status=%d body=%s",
			response.StatusCode,
			string(responseBody),
		)
	}
}
