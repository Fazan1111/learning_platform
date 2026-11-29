package repo

import "context"

// Dependencies probes the backing services with the caller's context.
type Dependencies struct {
	databasePing func(context.Context) error
	cachePing    func(context.Context) error
}

// NewDependencies constructs a repository for dependency probes.
func NewDependencies(databasePing, cachePing func(context.Context) error) Dependencies {
	return Dependencies{databasePing: databasePing, cachePing: cachePing}
}

// Check verifies access to PostgreSQL and Redis in order.
func (r Dependencies) Check(ctx context.Context) error {
	if err := r.databasePing(ctx); err != nil {
		return err
	}
	return r.cachePing(ctx)
}
