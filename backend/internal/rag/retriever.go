package rag

import (
	"context"
	"math"
	"sort"
	"strings"

	"nl-to-sql-platform/backend/internal/models"
	"nl-to-sql-platform/backend/internal/observability"
	"nl-to-sql-platform/backend/internal/repository"
)

type Retriever struct {
	repo *repository.Repository
}

func NewRetriever(repo *repository.Repository) *Retriever {
	return &Retriever{repo: repo}
}

type scoredChunk struct {
	chunk models.SchemaChunk
	score float64
}

func (r *Retriever) Retrieve(ctx context.Context, question string, topK int) ([]models.SchemaChunk, error) {
	observability.RAGRetrievals.Inc()

	chunks, err := r.repo.ListSchemaChunks(ctx)
	if err != nil {
		return nil, err
	}
	if topK <= 0 {
		topK = 5
	}

	qTokens := tokenize(question)
	var scored []scoredChunk
	for _, c := range chunks {
		score := cosineSimilarity(qTokens, tokenize(c.Content))
		if score > 0 {
			scored = append(scored, scoredChunk{chunk: c, score: score})
		}
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	if len(scored) > topK {
		scored = scored[:topK]
	}

	result := make([]models.SchemaChunk, len(scored))
	for i, s := range scored {
		result[i] = s.chunk
	}
	return result, nil
}

func BuildContext(chunks []models.SchemaChunk) string {
	var b strings.Builder
	for i, c := range chunks {
		b.WriteString("--- Chunk ")
		b.WriteString(itoa(i + 1))
		b.WriteString(" (")
		b.WriteString(c.SourceType)
		b.WriteString(") ---\n")
		b.WriteString(c.Content)
		b.WriteString("\n\n")
	}
	return b.String()
}

func tokenize(text string) map[string]float64 {
	words := strings.Fields(strings.ToLower(text))
	freq := make(map[string]float64)
	for _, w := range words {
		w = strings.Trim(w, ".,;:!?\"'()")
		if len(w) > 1 {
			freq[w]++
		}
	}
	return freq
}

func cosineSimilarity(a, b map[string]float64) float64 {
	var dot, normA, normB float64
	for k, va := range a {
		normA += va * va
		if vb, ok := b[k]; ok {
			dot += va * vb
		}
	}
	for _, vb := range b {
		normB += vb * vb
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
