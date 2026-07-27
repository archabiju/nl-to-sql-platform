package config

import (
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL string
	Port        string
	CORSOrigin  string
	OpenAIKey   string
	OpenAIModel string
	OpenAIBase  string
	OTelEndpoint string
	ServiceName string
	JWTSecret  string
}

func Load() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://nl2sql:nl2sql@localhost:5432/nl2sql?sslmode=disable"
	}

	cors := os.Getenv("CORS_ORIGIN")
	if cors == "" {
		cors = "http://localhost:5173"
	}

	model := os.Getenv("OPENAI_MODEL")
	if model == "" {
		model = "gpt-4o-mini"
	}

	base := os.Getenv("OPENAI_BASE_URL")
	if base == "" {
		base = "https://api.openai.com/v1"
	}

	otel := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if otel == "" {
		otel = "http://localhost:4318"
	}

	svc := os.Getenv("OTEL_SERVICE_NAME")
	if svc == "" {
		svc = "nl2sql-backend"
	}

	return Config{
		DatabaseURL:  dbURL,
		Port:         port,
		CORSOrigin:   cors,
		OpenAIKey:    os.Getenv("OPENAI_API_KEY"),
		OpenAIModel:  model,
		OpenAIBase:   base,
		OTelEndpoint: otel,
		ServiceName:  svc,
		JWTSecret:    os.Getenv("JWT_SECRET"),
	}
}

func (c Config) MaxRows() int {
	if v := os.Getenv("SQL_MAX_ROWS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return 1000
}
