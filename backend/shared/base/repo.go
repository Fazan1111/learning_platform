package base

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const listAllBatchSize = 500

// Repo provides common persistence operations for models with a BaseID.
type Repo[T any] struct {
	db *gorm.DB
}

// NewRepo creates a repository backed by a database or by an existing transaction.
func NewRepo[T any](db *gorm.DB) Repo[T] {
	return Repo[T]{db: db}
}

// WithTx returns a repository that runs its operations in the caller's transaction.
func (r Repo[T]) WithTx(tx *gorm.DB) Repo[T] {
	return NewRepo[T](tx)
}

// Create inserts an entity and loads any generated fields into it.
func (r Repo[T]) Create(ctx context.Context, entity *T) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(entity).Error
}

// FindByID loads one entity by its UUID.
func (r Repo[T]) FindByID(ctx context.Context, id string) (*T, error) {
	entity := new(T)
	if err := r.db.WithContext(ctx).Take(entity, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return entity, nil
}

// List reads a bounded page in stable ID order.
func (r Repo[T]) List(ctx context.Context, offset, limit int) ([]T, error) {
	if offset < 0 || limit < 1 || limit > 100 {
		return nil, errors.New("invalid list offset or limit")
	}

	var entities []T
	result := r.db.WithContext(ctx).Order("id").Offset(offset).Limit(limit).Find(&entities)
	return entities, result.Error
}

// ListAll reads every entity in stable primary-key order. It uses keyset
// batches so large tables do not require one unbounded database result set.
func (r Repo[T]) ListAll(ctx context.Context) ([]T, error) {
	entities := make([]T, 0)
	batch := make([]T, 0, listAllBatchSize)

	result := r.db.WithContext(ctx).FindInBatches(&batch, listAllBatchSize, func(_ *gorm.DB, _ int) error {
		entities = append(entities, batch...)
		return nil
	})
	if result.Error != nil {
		return nil, result.Error
	}
	return entities, nil
}

// UpdateByID applies caller-validated changes, including explicit zero values.
func (r Repo[T]) UpdateByID(ctx context.Context, id string, changes map[string]any) error {
	query := r.db.WithContext(ctx).Model(new(T)).Where("id = ?", id)
	result := query.Omit("id", "created_at", clause.Associations).Updates(changes)
	return requireAffectedRow(result)
}

// DeleteByID removes one entity. Services must enforce authorization before calling it.
func (r Repo[T]) DeleteByID(ctx context.Context, id string) error {
	return requireAffectedRow(r.db.WithContext(ctx).Delete(new(T), "id = ?", id))
}

func requireAffectedRow(result *gorm.DB) error {
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
