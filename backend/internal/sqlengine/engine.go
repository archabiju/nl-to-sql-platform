package sqlengine

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Validator struct {
	allowedTables []string
}

func NewValidator() *Validator {
	return &Validator{
		allowedTables: []string{"customers", "orders", "products", "query_logs", "query_metrics_daily", "schema_chunks"},
	}
}

func (v *Validator) Validate(query string) error {
	normalized := strings.ToUpper(strings.TrimSpace(query))

	if normalized == "" {
		return fmt.Errorf("empty SQL query")
	}

	forbidden := []string{"INSERT ", "UPDATE ", "DELETE ", "DROP ", "ALTER ", "TRUNCATE ", "CREATE ", "GRANT ", "REVOKE "}
	for _, kw := range forbidden {
		if strings.Contains(normalized, kw) {
			return fmt.Errorf("forbidden keyword detected: %s", strings.TrimSpace(kw))
		}
	}

	if !strings.HasPrefix(normalized, "SELECT") && !strings.HasPrefix(normalized, "WITH") {
		return fmt.Errorf("only SELECT queries are allowed")
	}

	return nil
}

type Executor struct {
	pool    *pgxpool.Pool
	maxRows int
}

func NewExecutor(pool *pgxpool.Pool, maxRows int) *Executor {
	return &Executor{pool: pool, maxRows: maxRows}
}

func (e *Executor) Execute(ctx context.Context, query string) ([]string, []map[string]interface{}, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	rows, err := e.pool.Query(ctx, query)
	if err != nil {
		return nil, nil, fmt.Errorf("execute SQL: %w", err)
	}
	defer rows.Close()

	fieldDescs := rows.FieldDescriptions()
	columns := make([]string, len(fieldDescs))
	for i, fd := range fieldDescs {
		columns[i] = string(fd.Name)
	}

	var results []map[string]interface{}
	for rows.Next() {
		if len(results) >= e.maxRows {
			break
		}
		values, err := rows.Values()
		if err != nil {
			return nil, nil, err
		}
		row := make(map[string]interface{}, len(columns))
		for i, col := range columns {
			row[col] = normalizeValue(values[i])
		}
		results = append(results, row)
	}
	return columns, results, rows.Err()
}

func normalizeValue(v interface{}) interface{} {
	switch val := v.(type) {
	case pgtype.Numeric:
		f, _ := val.Float64Value()
		if f.Valid {
			return f.Float64
		}
		return 0
	case []byte:
		if f, err := strconv.ParseFloat(string(val), 64); err == nil {
			return f
		}
		return string(val)
	default:
		return v
	}
}
