package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client interface {
	GenerateSQL(ctx context.Context, question, ragContext string) (sql, explanation string, tokens int, err error)
}

type OpenAIClient struct {
	apiKey  string
	model   string
	baseURL string
	client  *http.Client
}

func NewClient(apiKey, model, baseURL string) Client {
	if apiKey == "" {
		return &MockClient{}
	}
	return &OpenAIClient{
		apiKey:  apiKey,
		model:   model,
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 60 * time.Second},
	}
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		TotalTokens int `json:"total_tokens"`
	} `json:"usage"`
}

func (c *OpenAIClient) GenerateSQL(ctx context.Context, question, ragContext string) (string, string, int, error) {
	prompt := fmt.Sprintf(`You are a SQL expert. Generate a PostgreSQL SELECT query.

Context from knowledge base:
%s

Rules:
- SELECT only, no INSERT/UPDATE/DELETE/DROP
- Max 1000 rows (use LIMIT)
- Return JSON: {"sql": "...", "explanation": "..."}

Question: %s`, ragContext, question)

	body, _ := json.Marshal(chatRequest{
		Model: c.model,
		Messages: []chatMessage{
			{Role: "system", Content: "You output valid JSON only."},
			{Role: "user", Content: prompt},
		},
	})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", "", 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return "", "", 0, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return "", "", 0, fmt.Errorf("openai error %d: %s", resp.StatusCode, string(respBody))
	}

	var result chatResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", "", 0, err
	}
	if len(result.Choices) == 0 {
		return "", "", 0, fmt.Errorf("no LLM response")
	}

	var parsed struct {
		SQL         string `json:"sql"`
		Explanation string `json:"explanation"`
	}
	content := result.Choices[0].Message.Content
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		return "", "", result.Usage.TotalTokens, fmt.Errorf("parse LLM JSON: %w", err)
	}
	return parsed.SQL, parsed.Explanation, result.Usage.TotalTokens, nil
}

// MockClient generates SQL from RAG context without an external API (demo mode).
type MockClient struct{}

func (m *MockClient) GenerateSQL(_ context.Context, question, ragContext string) (string, string, int, error) {
	q := strings.ToLower(question)

	switch {
	case (strings.Contains(q, "year") || strings.Contains(q, "5 year") || strings.Contains(q, "last 5")) &&
		(strings.Contains(q, "revenue") || strings.Contains(q, "sales") || strings.Contains(q, "company")):
		return `SELECT EXTRACT(YEAR FROM order_date)::INT AS year,
       SUM(amount) AS revenue
FROM orders
WHERE status = 'completed'
  AND order_date >= CURRENT_DATE - INTERVAL '5 years'
GROUP BY EXTRACT(YEAR FROM order_date)
ORDER BY year ASC`, "Company revenue by year for the last 5 years.", 110, nil

	case strings.Contains(q, "revenue") && (strings.Contains(q, "month") || strings.Contains(q, "trend")):
		return `SELECT TO_CHAR(order_date, 'YYYY-MM') AS month,
       SUM(amount) AS revenue
FROM orders
WHERE status = 'completed'
GROUP BY TO_CHAR(order_date, 'YYYY-MM')
ORDER BY month ASC`, "Monthly revenue trend over all order history.", 105, nil

	case strings.Contains(q, "top") && (strings.Contains(q, "customer") || strings.Contains(q, "revenue")):
		return `SELECT c.name, SUM(o.amount) AS revenue
FROM customers c
JOIN orders o ON c.id = o.customer_id
WHERE o.status = 'completed'
GROUP BY c.id, c.name
ORDER BY revenue DESC
LIMIT 10`, "Top customers ranked by total completed order revenue.", 120, nil

	case strings.Contains(q, "region"):
		return `SELECT c.region, COUNT(o.id) AS order_count, SUM(o.amount) AS total_revenue
FROM customers c
JOIN orders o ON c.id = o.customer_id
GROUP BY c.region
ORDER BY total_revenue DESC`, "Orders and revenue grouped by customer region.", 95, nil

	case strings.Contains(q, "recent") || strings.Contains(q, "latest"):
		return `SELECT c.name, o.amount, o.status, o.order_date
FROM orders o
JOIN customers c ON o.customer_id = c.id
ORDER BY o.order_date DESC
LIMIT 20`, "Most recent orders with customer names.", 88, nil

	case strings.Contains(q, "product"):
		return `SELECT name, category, price FROM products ORDER BY price DESC`, "All products sorted by price.", 60, nil

	case strings.Contains(q, "pending"):
		return `SELECT c.name, o.amount, o.order_date
FROM orders o
JOIN customers c ON o.customer_id = c.id
WHERE o.status = 'pending'`, "Pending orders with customer details.", 75, nil

	default:
		return `SELECT c.name, o.amount, o.order_date
FROM orders o
JOIN customers c ON o.customer_id = c.id
ORDER BY o.order_date DESC
LIMIT 50`, "Default: recent orders (mock LLM — set OPENAI_API_KEY for real generation). Context used: " + summarizeContext(ragContext), 100, nil
	}
}

func summarizeContext(ctx string) string {
	if len(ctx) > 120 {
		return ctx[:120] + "..."
	}
	return ctx
}
