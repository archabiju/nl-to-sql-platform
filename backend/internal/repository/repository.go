package repository

import (
	"context"
	"fmt"
	"time"

	"nl-to-sql-platform/backend/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

func (r *Repository) ListSchemaChunks(ctx context.Context) ([]models.SchemaChunk, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, content, source_type, COALESCE(metadata, '{}'::jsonb)
		FROM schema_chunks ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chunks []models.SchemaChunk
	for rows.Next() {
		var c models.SchemaChunk
		if err := rows.Scan(&c.ID, &c.Content, &c.SourceType, &c.Metadata); err != nil {
			return nil, err
		}
		chunks = append(chunks, c)
	}
	return chunks, rows.Err()
}

func (r *Repository) InsertQueryLog(ctx context.Context, log models.QueryLog, departmentID *int) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO query_logs
			(request_id, user_id, org_id, department_id, question, generated_sql, status,
			 row_count, latency_ms, llm_tokens, rag_chunks_used, error_message)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		RETURNING id`,
		log.RequestID, log.UserID, log.OrgID, departmentID, log.Question, log.GeneratedSQL,
		log.Status, log.RowCount, log.LatencyMS, log.LLMTokens, log.RAGChunksUsed, nullIfEmpty(log.ErrorMessage),
	).Scan(&id)
	if err != nil {
		return 0, err
	}

	_ = r.updateDailyMetrics(ctx, log.Status, log.LatencyMS, log.UserID)
	return id, nil
}

func (r *Repository) updateDailyMetrics(ctx context.Context, status string, latencyMS int, userID string) error {
	success := status == "success"
	_, err := r.pool.Exec(ctx, `
		INSERT INTO query_metrics_daily (metric_date, total_queries, successful_queries, failed_queries, avg_latency_ms, unique_users)
		VALUES (CURRENT_DATE, 1, $1, $2, $3, 1)
		ON CONFLICT (metric_date) DO UPDATE SET
			total_queries = query_metrics_daily.total_queries + 1,
			successful_queries = query_metrics_daily.successful_queries + $1,
			failed_queries = query_metrics_daily.failed_queries + $2,
			avg_latency_ms = (
				(query_metrics_daily.avg_latency_ms * query_metrics_daily.total_queries) + $3
			) / (query_metrics_daily.total_queries + 1)`,
		boolToInt(success), boolToInt(!success), latencyMS,
	)
	return err
}

func (r *Repository) ListQueryLogs(ctx context.Context, limit int, departmentID *int, orgID string) ([]models.QueryLog, error) {
	if limit <= 0 {
		limit = 50
	}
	query := `
		SELECT id, request_id, user_id, org_id, question, COALESCE(generated_sql,''),
		       status, row_count, latency_ms, llm_tokens, rag_chunks_used,
		       COALESCE(error_message,''), feedback, created_at
		FROM query_logs WHERE org_id = $1`
	args := []interface{}{orgID}
	if departmentID != nil {
		query += ` AND department_id = $2`
		args = append(args, *departmentID)
	}
	query += fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d`, len(args)+1)
	args = append(args, limit)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.QueryLog
	for rows.Next() {
		var l models.QueryLog
		if err := rows.Scan(
			&l.ID, &l.RequestID, &l.UserID, &l.OrgID, &l.Question, &l.GeneratedSQL,
			&l.Status, &l.RowCount, &l.LatencyMS, &l.LLMTokens, &l.RAGChunksUsed,
			&l.ErrorMessage, &l.Feedback, &l.CreatedAt,
		); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, rows.Err()
}

func (r *Repository) UpdateFeedback(ctx context.Context, queryLogID, score int) error {
	tag, err := r.pool.Exec(ctx, `UPDATE query_logs SET feedback = $1 WHERE id = $2`, score, queryLogID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("query log %d not found", queryLogID)
	}
	return nil
}

func (r *Repository) GetMetricsSummary(ctx context.Context) (map[string]interface{}, error) {
	var total, success, failed int
	var avgLatency float64
	err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(total_queries),0), COALESCE(SUM(successful_queries),0),
		       COALESCE(SUM(failed_queries),0), COALESCE(AVG(avg_latency_ms),0)
		FROM query_metrics_daily WHERE metric_date >= CURRENT_DATE - INTERVAL '7 days'`).
		Scan(&total, &success, &failed, &avgLatency)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"period":            "7d",
		"total_queries":     total,
		"successful_queries": success,
		"failed_queries":    failed,
		"avg_latency_ms":    avgLatency,
		"generated_at":      time.Now().UTC(),
	}, nil
}

func nullIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
