package service

import (
	"context"
	"time"

	"aipath/backend/internal/health/repo"
)

// HealthService defines application readiness use cases.
type HealthService interface {
	Ready(context.Context) error
}

type healthService struct {
	dependencies repo.Dependencies
}

var _ HealthService = healthService{}

// NewHealthService builds a health service with its dependency repository.
func NewHealthService(dependencies repo.Dependencies) HealthService {
	return healthService{dependencies: dependencies}
}

// Ready checks dependencies within a deadline derived from the request.
func (s healthService) Ready(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return s.dependencies.Check(ctx)
}
