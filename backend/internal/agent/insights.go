package agent

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

func GenerateInsights(question string, columns []string, rows []map[string]interface{}) []string {
	if len(rows) == 0 {
		return []string{"No data returned for this query."}
	}

	var insights []string
	q := strings.ToLower(question)

	yCol := findNumericColumn(columns)
	xCol := findLabelColumn(columns)

	if yCol != "" && isTimeLike(xCol) {
		insights = append(insights, yearOverYearInsights(xCol, yCol, rows)...)
	}

	if strings.Contains(q, "top") || strings.Contains(q, "customer") {
		if top := topRowInsight(columns, rows); top != "" {
			insights = append(insights, top)
		}
	}

	if strings.Contains(q, "region") {
		if region := regionInsight(columns, rows); region != "" {
			insights = append(insights, region)
		}
	}

	if len(insights) == 0 {
		insights = append(insights, fmt.Sprintf("Retrieved %d records matching your question.", len(rows)))
		if yCol != "" {
			if total := sumColumn(yCol, rows); total > 0 {
				insights = append(insights, fmt.Sprintf("Combined %s: $%.0f.", yCol, total))
			}
		}
	}

	return insights
}

func SuggestFollowUps(question string, columns []string, rows []map[string]interface{}) []string {
	q := strings.ToLower(question)
	var followUps []string

	if strings.Contains(q, "year") || strings.Contains(q, "5 year") {
		followUps = append(followUps,
			"Which region contributed most to revenue?",
			"Show monthly revenue trend for the latest year",
			"Who are the top 5 customers by revenue?",
		)
	} else if strings.Contains(q, "customer") || strings.Contains(q, "top") {
		followUps = append(followUps,
			"What is the company revenue for the last 5 years?",
			"Break down revenue by region",
			"Show pending orders",
		)
	} else if strings.Contains(q, "region") {
		followUps = append(followUps,
			"Which customers drive the most revenue in North America?",
			"Show revenue trend over time",
		)
	} else {
		followUps = append(followUps,
			"What is the company revenue for the last 5 years?",
			"Show top 10 customers by revenue",
			"Orders grouped by region",
		)
	}

	if len(followUps) > 3 {
		followUps = followUps[:3]
	}
	_ = columns
	_ = rows
	return followUps
}

func BuildAnswer(question string, insights []string, rowCount int, selfCorrected bool) string {
	var b strings.Builder
	b.WriteString("Based on your question — \"")
	b.WriteString(question)
	b.WriteString("\" — here's what I found:\n\n")

	for i, insight := range insights {
		b.WriteString(fmt.Sprintf("%d. %s\n", i+1, insight))
	}

	b.WriteString(fmt.Sprintf("\nAnalyzed %d data points", rowCount))
	if selfCorrected {
		b.WriteString(" (I self-corrected the SQL after an initial error)")
	}
	b.WriteString(".")
	return b.String()
}

func yearOverYearInsights(xCol, yCol string, rows []map[string]interface{}) []string {
	type point struct {
		label string
		value float64
	}
	var points []point
	for _, row := range rows {
		points = append(points, point{
			label: fmt.Sprint(row[xCol]),
			value: toFloat(row[yCol]),
		})
	}
	sort.Slice(points, func(i, j int) bool {
		return points[i].label < points[j].label
	})

	if len(points) < 2 {
		if len(points) == 1 {
			return []string{fmt.Sprintf("Revenue in %s was $%.0f.", points[0].label, points[0].value)}
		}
		return nil
	}

	labeledPoints := make([]labeled, len(points))
	for i, p := range points {
		labeledPoints[i] = labeled{p.label, p.value}
	}

	first, last := points[0], points[len(points)-1]
	growth := ((last.value - first.value) / first.value) * 100
	total := sumColumn(yCol, rows)

	return []string{
		fmt.Sprintf("Total revenue across all years: $%.0f.", total),
		fmt.Sprintf("Revenue grew from $%.0f (%s) to $%.0f (%s) — a %.1f%% change.", first.value, first.label, last.value, last.label, growth),
		fmt.Sprintf("Peak year: %s with $%.0f.", peakLabel(labeledPoints), peakValue(labeledPoints)),
	}
}

func topRowInsight(columns []string, rows []map[string]interface{}) string {
	nameCol := ""
	valCol := findNumericColumn(columns)
	for _, c := range columns {
		if strings.Contains(strings.ToLower(c), "name") {
			nameCol = c
			break
		}
	}
	if nameCol == "" || valCol == "" || len(rows) == 0 {
		return ""
	}
	top := rows[0]
	return fmt.Sprintf("Top performer: %s with $%.0f.", top[nameCol], toFloat(top[valCol]))
}

func regionInsight(columns []string, rows []map[string]interface{}) string {
	regionCol, valCol := "", findNumericColumn(columns)
	for _, c := range columns {
		if strings.Contains(strings.ToLower(c), "region") {
			regionCol = c
			break
		}
	}
	if regionCol == "" || valCol == "" {
		return ""
	}
	var best string
	var bestVal float64
	for _, row := range rows {
		v := toFloat(row[valCol])
		if v > bestVal {
			bestVal = v
			best = fmt.Sprint(row[regionCol])
		}
	}
	if best == "" {
		return ""
	}
	return fmt.Sprintf("Highest revenue region: %s ($%.0f).", best, bestVal)
}

func findNumericColumn(columns []string) string {
	hints := []string{"revenue", "amount", "total", "count", "sum", "price"}
	for _, c := range columns {
		for _, h := range hints {
			if strings.Contains(strings.ToLower(c), h) {
				return c
			}
		}
	}
	if len(columns) >= 2 {
		return columns[1]
	}
	return ""
}

func findLabelColumn(columns []string) string {
	if len(columns) > 0 {
		return columns[0]
	}
	return ""
}

func isTimeLike(col string) bool {
	hints := []string{"year", "month", "date", "quarter", "period"}
	for _, h := range hints {
		if strings.Contains(strings.ToLower(col), h) {
			return true
		}
	}
	return false
}

func sumColumn(col string, rows []map[string]interface{}) float64 {
	var total float64
	for _, row := range rows {
		total += toFloat(row[col])
	}
	return total
}

func toFloat(v interface{}) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int:
		return float64(n)
	case int64:
		return float64(n)
	default:
		return 0
	}
}

type labeled struct {
	label string
	value float64
}

func peakLabel(points []labeled) string {
	if len(points) == 0 {
		return ""
	}
	best := points[0]
	for _, p := range points[1:] {
		if p.value > best.value {
			best = p
		}
	}
	return best.label
}

func peakValue(points []labeled) float64 {
	if len(points) == 0 {
		return 0
	}
	best := points[0].value
	for _, p := range points[1:] {
		if p.value > best {
			best = p.value
		}
	}
	return best
}

func PlanSteps(question string) string {
	return fmt.Sprintf(
		"Plan: For \"%s\" I will (1) search the knowledge base, (2) generate SQL, (3) validate safety, (4) execute query, (5) analyze results and suggest follow-ups.",
		truncate(question, 60),
	)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}

func FixSQL(sql string, errMsg string) string {
	fixed := sql
	if strings.Contains(strings.ToLower(errMsg), "column") {
		fixed = strings.ReplaceAll(fixed, "sales", "amount")
		fixed = strings.ReplaceAll(fixed, "revenue", "amount")
	}
	if strings.Contains(strings.ToLower(errMsg), "syntax") {
		fixed = strings.TrimSpace(fixed)
	}
	return fixed
}

func ShouldRetry(errMsg string, attempt int) bool {
	return attempt < 2 && (strings.Contains(strings.ToLower(errMsg), "column") ||
		strings.Contains(strings.ToLower(errMsg), "syntax"))
}

func GrowthPct(a, b float64) float64 {
	if a == 0 {
		return 0
	}
	return math.Abs(((b - a) / a) * 100)
}
