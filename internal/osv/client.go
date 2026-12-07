package osv

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const defaultURL = "https://api.osv.dev/v1/querybatch"

// Client — клиент для OSV.dev API.
type Client struct {
	httpClient *http.Client
	baseURL    string // Вынесено для тестируемости
}

// NewClient создаёт клиент с таймаутом.
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 15 * time.Second},
		baseURL:    defaultURL,
	}
}

// CheckBatch отправляет пакеты на проверку.
func (c *Client) CheckBatch(ctx context.Context, queries []Query) (*BatchResponse, error) {
	if len(queries) == 0 {
		return &BatchResponse{}, nil
	}

	reqBody, err := json.Marshal(BatchRequest{Queries: queries})
	if err != nil {
		return nil, fmt.Errorf("ошибка маршалинга запроса: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("ошибка создания HTTP-запроса: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ошибка HTTP-запроса к OSV: %w", err)
	}
	// Явно игнорируем ошибку Close тела ответа.
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OSV вернул статус %d", resp.StatusCode)
	}

	var batchResp BatchResponse
	if err := json.NewDecoder(resp.Body).Decode(&batchResp); err != nil {
		return nil, fmt.Errorf("ошибка декодирования ответа OSV: %w", err)
	}

	return &batchResp, nil
}
