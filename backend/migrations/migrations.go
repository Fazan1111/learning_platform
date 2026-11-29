package migrations

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jackc/pgx/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"

	authmodel "aipath/backend/internal/auth/model"
	"aipath/backend/internal/catalog/model"
	learningmodel "aipath/backend/internal/learning/model"
)

// Apply migrates the catalog from GORM models under a transaction-scoped PostgreSQL lock.
func Apply(ctx context.Context, db *sql.DB) error {
	orm, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{
		DisableAutomaticPing: true,
		Logger:               logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return fmt.Errorf("initialize migration database: %w", err)
	}

	return orm.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(652145583321991)").Error; err != nil {
			return fmt.Errorf("lock catalog migration: %w", err)
		}

		if err := tx.AutoMigrate(
			&model.Domain{},
			&model.LearningPath{},
			&model.Course{},
			&model.LearningPathCourse{},
			&model.CoursePrerequisite{},
			&model.Module{},
			&model.Lesson{},
			&model.LessonPrerequisite{},
			&model.LessonExample{},
			&model.DomainTranslation{},
			&model.LearningPathTranslation{},
			&model.CourseTranslation{},
			&model.ModuleTranslation{},
			&model.LessonTranslation{},
			&model.LessonExampleTranslation{},
			&model.DomainSlugAlias{},
			&model.LearningPathSlugAlias{},
			&model.CourseSlugAlias{},
			&model.CatalogGeneration{},
			&authmodel.User{},
			&authmodel.AuthIdentity{},
			&authmodel.Session{},
			&authmodel.AuthToken{},
			&learningmodel.UserLearningPath{},
			&learningmodel.LessonProgress{},
			&learningmodel.Bookmark{},
		); err != nil {
			return fmt.Errorf("auto-migrate catalog models: %w", err)
		}

		// GORM tags cannot express deferrable unique constraints. Keep atomic reordering available on both schemas.
		if err := ensureCatalogOrdering(tx); err != nil {
			return err
		}

		generation := model.CatalogGeneration{Singleton: true, Generation: 1}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&generation).Error
	})
}

// GrantCatalogRead gives the runtime role read access to the public catalog data.
func GrantCatalogRead(ctx context.Context, db *sql.DB, role string) error {
	if role == "" {
		return nil
	}
	query := `GRANT SELECT ON
		domains, learning_paths, courses, learning_path_courses, modules, lessons, lesson_examples,
		domain_translations, learning_path_translations, course_translations, module_translations,
		lesson_translations, lesson_example_translations, domain_slug_aliases, learning_path_slug_aliases,
		course_slug_aliases, catalog_generation TO ` + pgx.Identifier{role}.Sanitize()
	if _, err := db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("grant runtime catalog reads: %w", err)
	}
	return nil
}

func ensureCatalogOrdering(tx *gorm.DB) error {
	// GORM does not inherit an index tag placed on an embedded BaseID.
	if err := tx.Exec(`
		CREATE INDEX IF NOT EXISTS domains_status_order ON domains (status, sort_order, id);
		CREATE INDEX IF NOT EXISTS path_dom_ord ON learning_paths (domain_id, status, sort_order, id);
		CREATE INDEX IF NOT EXISTS course_dom_ord ON courses (domain_id, status, sort_order, id);
		CREATE INDEX IF NOT EXISTS mod_course_ord ON modules (course_id, status, sort_order, id);
		CREATE INDEX IF NOT EXISTS lesson_order ON lessons (module_id, status, sort_order, id);
	`).Error; err != nil {
		return fmt.Errorf("create catalog ordering indexes: %w", err)
	}

	if !tx.Migrator().HasConstraint(&model.LearningPathCourse{}, "learning_path_courses_path_id_sort_order_key") {
		if err := tx.Exec(`
			ALTER TABLE learning_path_courses ADD CONSTRAINT learning_path_courses_path_id_sort_order_key
			UNIQUE (path_id, sort_order) DEFERRABLE INITIALLY IMMEDIATE
		`).Error; err != nil {
			return fmt.Errorf("enforce learning path course order: %w", err)
		}
	}

	if !tx.Migrator().HasConstraint(&model.LessonExample{}, "lesson_examples_lesson_id_sort_order_key") {
		if err := tx.Exec(`
			ALTER TABLE lesson_examples ADD CONSTRAINT lesson_examples_lesson_id_sort_order_key
			UNIQUE (lesson_id, sort_order) DEFERRABLE INITIALLY IMMEDIATE
		`).Error; err != nil {
			return fmt.Errorf("enforce lesson example order: %w", err)
		}
	}

	return nil
}

// GrantAuthAccess grants the application role access to authentication and personal learning-state tables.
func GrantAuthAccess(ctx context.Context, db *sql.DB, role string) error {
	if role == "" {
		return nil
	}
	query := `GRANT SELECT, INSERT, UPDATE, DELETE ON
		users, auth_identities, sessions, auth_tokens,
		user_learning_paths, lesson_progress, bookmarks TO ` +
		pgx.Identifier{role}.Sanitize()
	if _, err := db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("grant runtime auth access: %w", err)
	}
	return nil
}
