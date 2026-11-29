package service

import (
	"context"
	"time"

	"aipath/backend/internal/health/repo"
)

// Health checks whether the application can serve requests.
type Health struct {
	dependencies repo.Dependencies
}

// NewHealth builds a health service with its dependency repository.
func NewHealth(dependencies repo.Dependencies) Health {
	return Health{dependencies: dependencies}
}

// Ready checks dependencies within a deadline derived from the request.
func (s Health) Ready(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return s.dependencies.Check(ctx)
}
