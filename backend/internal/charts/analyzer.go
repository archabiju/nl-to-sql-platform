package charts

import (
	"fmt"
	"strings"

	"nl-to-sql-platform/backend/internal/models"
)

var timeColumns = []string{"year", "month", "quarter", "date", "order_date", "period", "week"}
var numericHints = []string{"revenue", "amount", "total", "count", "sum", "avg", "price", "sales", "value"}

func Analyze(question string, columns []string, rows []map[string]interface{}) *models.ChartConfig {
	if len(columns) == 0 || len(rows) == 0 {
		return &models.ChartConfig{Type: "table", Title: question}
	}

	xCol, yCol := detectAxes(columns)
	if xCol != "" && yCol != "" {
		chartType := "bar"
		if isTimeColumn(xCol) {
			chartType = "line"
		}
		summary := buildSummary(yCol, rows)
		return &models.ChartConfig{
			Type:    chartType,
			Title:   formatTitle(question),
			XAxis:   xCol,
			YAxis:   yCol,
			Summary: summary,
		}
	}

	return &models.ChartConfig{Type: "table", Title: formatTitle(question)}
}

func detectAxes(columns []string) (string, string) {
	var xCol, yCol string
	for _, col := range columns {
		lower := strings.ToLower(col)
		if xCol == "" && (isTimeColumn(lower) || isCategoryColumn(lower)) {
			xCol = col
		}
		if yCol == "" && isNumericHint(lower) {
			yCol = col
		}
	}
	if xCol == "" && len(columns) >= 2 {
		xCol = columns[0]
	}
	if yCol == "" && len(columns) >= 2 {
		for _, col := range columns[1:] {
			if col != xCol {
				yCol = col
				break
			}
		}
	}
	return xCol, yCol
}

func isTimeColumn(col string) bool {
	for _, hint := range timeColumns {
		if strings.Contains(col, hint) {
			return true
		}
	}
	return false
}

func isCategoryColumn(col string) bool {
	categories := []string{"name", "region", "category", "department", "customer", "product", "status"}
	for _, c := range categories {
		if strings.Contains(col, c) {
			return true
		}
	}
	return false
}

func isNumericHint(col string) bool {
	for _, hint := range numericHints {
		if strings.Contains(col, hint) {
			return true
		}
	}
	return false
}

func formatTitle(question string) string {
	q := strings.TrimSpace(question)
	if len(q) == 0 {
		return "Query Results"
	}
	if len(q) > 80 {
		return q[:77] + "..."
	}
	return q
}

func buildSummary(yCol string, rows []map[string]interface{}) string {
	var total float64
	for _, row := range rows {
		if v, ok := toFloat(row[yCol]); ok {
			total += v
		}
	}
	if total > 0 && strings.Contains(strings.ToLower(yCol), "revenue") {
		return fmt.Sprintf("Total revenue: $%.0f across %d periods", total, len(rows))
	}
	if total > 0 {
		return fmt.Sprintf("Total %s: %.0f", yCol, total)
	}
	return fmt.Sprintf("%d data points", len(rows))
}

func toFloat(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	default:
		return 0, false
	}
}
