package observability

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	QueriesTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "nl2sql_queries_total",
			Help: "Total NL to SQL queries processed",
		},
		[]string{"status"},
	)

	QueryDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "nl2sql_query_duration_seconds",
			Help:    "Query processing duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"stage"},
	)

	LLMTokensTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "nl2sql_llm_tokens_total",
			Help: "Total LLM tokens consumed",
		},
	)

	RAGRetrievals = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "nl2sql_rag_retrievals_total",
			Help: "Total RAG retrieval operations",
		},
	)
)
