package importer

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"aipath/backend/internal/catalog/model"
	"aipath/backend/shared/base"
)

// Apply publishes a previously validated manifest in one transaction.
func (m *Manifest) Apply(ctx context.Context, db *gorm.DB) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(652145583321991)").Error; err != nil {
			return err
		}
		if err := m.apply(tx); err != nil {
			return err
		}
		result := tx.Model(&model.CatalogGeneration{}).
			Where("singleton = ?", true).UpdateColumn("generation", gorm.Expr("generation + 1"))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errors.New("catalog generation row is missing")
		}
		return nil
	})
}

func (m *Manifest) apply(tx *gorm.DB) error {
	for _, domain := range m.Domains {
		if err := upsertDomain(tx, domain); err != nil {
			return fmt.Errorf("domain %s: %w", domain.ID, err)
		}
	}
	for _, course := range m.Courses {
		if err := upsertCourse(tx, course); err != nil {
			return fmt.Errorf("course %s: %w", course.ID, err)
		}
	}
	for _, path := range m.Paths {
		if err := upsertPath(tx, path); err != nil {
			return fmt.Errorf("path %s: %w", path.ID, err)
		}
	}
	if err := m.replacePrerequisites(tx); err != nil {
		return err
	}
	return validateStoredPrerequisites(tx)
}

func upsertDomain(tx *gorm.DB, item Entry) error {
	if err := preserveAlias(tx, item, "domains", "domain_slug_aliases", "domain_id"); err != nil {
		return err
	}
	domain := model.Domain{Model: identity(item.ID), Slug: item.Slug, Status: item.Status, SortOrder: item.Order}
	if err := saveEntity(tx, &domain, "slug", "status", "sort_order"); err != nil {
		return err
	}
	for _, locale := range locales {
		text := item.Translations[locale]
		row := model.DomainTranslation{DomainID: item.ID, Locale: locale, Title: text.Title, Summary: text.Summary}
		if err := upsert(tx, &row, []string{"domain_id", "locale"}, "title", "summary"); err != nil {
			return err
		}
	}
	return nil
}

func upsertCourse(tx *gorm.DB, item courseEntry) error {
	if err := preserveAlias(tx, item.Entry, "courses", "course_slug_aliases", "course_id"); err != nil {
		return err
	}
	course := model.Course{
		Model: identity(item.ID), Slug: item.Slug, Status: item.Status,
		SortOrder: item.Order, DomainID: item.DomainID, Level: item.Level,
	}
	if err := saveEntity(tx, &course, "slug", "status", "sort_order", "domain_id", "level"); err != nil {
		return err
	}
	for _, locale := range locales {
		text := item.Translations[locale]
		row := model.CourseTranslation{CourseID: item.ID, Locale: locale, Title: text.Title, Summary: text.Summary}
		if err := upsert(tx, &row, []string{"course_id", "locale"}, "title", "summary"); err != nil {
			return err
		}
	}
	for _, module := range item.Modules {
		if err := upsertModule(tx, item.ID, module); err != nil {
			return err
		}
	}
	return nil
}

func upsertModule(tx *gorm.DB, courseID string, item moduleEntry) error {
	module := model.Module{
		Model: identity(item.ID), Slug: item.Slug, Status: item.Status, SortOrder: item.Order, CourseID: courseID,
	}
	if err := saveEntity(tx, &module, "slug", "status", "sort_order", "course_id"); err != nil {
		return err
	}
	for _, locale := range locales {
		text := item.Translations[locale]
		row := model.ModuleTranslation{ModuleID: item.ID, Locale: locale, Title: text.Title, Summary: text.Summary}
		if err := upsert(tx, &row, []string{"module_id", "locale"}, "title", "summary"); err != nil {
			return err
		}
	}
	for _, lesson := range item.Lessons {
		if err := upsertLesson(tx, item.ID, lesson); err != nil {
			return err
		}
	}
	return nil
}

func upsertLesson(tx *gorm.DB, moduleID string, item lessonEntry) error {
	lesson := model.Lesson{
		Model: identity(item.ID), Slug: item.Slug, Status: item.Status, SortOrder: item.Order,
		ModuleID: moduleID, EstimatedMinutes: item.Minutes, ContentVersion: item.Version,
	}
	if item.ReviewedAt != "" {
		reviewed, err := time.Parse(time.DateOnly, item.ReviewedAt)
		if err != nil {
			return err
		}
		lesson.ReviewedAt = &reviewed
	}
	var version int
	if err := tx.Model(&model.Lesson{}).
		Select("content_version").Where("id = ?", item.ID).Scan(&version).Error; err != nil {
		return err
	}
	if version > item.Version {
		return fmt.Errorf("lesson %s cannot decrease its content version", item.ID)
	}
	columns := []string{"slug", "status", "sort_order", "module_id", "estimated_minutes", "content_version", "reviewed_at"}
	if err := saveEntity(tx, &lesson, columns...); err != nil {
		return err
	}
	for _, locale := range locales {
		text := item.Translations[locale]
		row := model.LessonTranslation{
			LessonID: item.ID, Locale: locale, Title: text.Title, Summary: text.Summary, Body: text.body,
		}
		if err := upsert(tx, &row, []string{"lesson_id", "locale"}, "title", "summary", "body"); err != nil {
			return err
		}
	}
	return upsertExamples(tx, item)
}

func upsertExamples(tx *gorm.DB, item lessonEntry) error {
	// Updates may swap positions. Validate the unique order at transaction commit.
	if err := tx.Exec("SET CONSTRAINTS lesson_examples_lesson_id_sort_order_key DEFERRED").Error; err != nil {
		return err
	}
	for order, example := range item.Examples {
		status := example.Status
		if status == "" {
			status = "published"
		}
		row := model.LessonExample{
			Model: identity(example.ID), LessonID: item.ID, Type: example.Type,
			Status: status, Category: example.Category, SortOrder: order,
		}
		if err := saveEntity(tx, &row, "lesson_id", "type", "status", "category", "sort_order"); err != nil {
			return err
		}
		for _, locale := range locales {
			text := example.Translations[locale]
			translation := model.LessonExampleTranslation{
				LessonExampleID: example.ID, Locale: locale, Title: text.Title, Body: text.Body,
			}
			key := []string{"lesson_example_id", "locale"}
			if err := upsert(tx, &translation, key, "title", "body"); err != nil {
				return err
			}
		}
	}
	return nil
}

func upsertPath(tx *gorm.DB, item pathEntry) error {
	if err := preserveAlias(tx, item.Entry, "learning_paths", "learning_path_slug_aliases", "path_id"); err != nil {
		return err
	}
	path := model.LearningPath{
		Model: identity(item.ID), Slug: item.Slug, Status: item.Status, SortOrder: item.Order, DomainID: item.DomainID,
	}
	if err := saveEntity(tx, &path, "slug", "status", "sort_order", "domain_id"); err != nil {
		return err
	}
	for _, locale := range locales {
		text := item.Translations[locale]
		row := model.LearningPathTranslation{PathID: item.ID, Locale: locale, Title: text.Title, Summary: text.Summary}
		if err := upsert(tx, &row, []string{"path_id", "locale"}, "title", "summary"); err != nil {
			return err
		}
	}
	if item.Courses == nil {
		return nil
	}
	if err := tx.Where("path_id = ?", item.ID).Delete(&model.LearningPathCourse{}).Error; err != nil {
		return err
	}
	for order, courseID := range item.Courses {
		row := model.LearningPathCourse{PathID: item.ID, CourseID: courseID, SortOrder: order}
		if err := tx.Omit(clause.Associations).Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}

func (m *Manifest) replacePrerequisites(tx *gorm.DB) error {
	for _, course := range m.Courses {
		if course.Prerequisites != nil {
			if err := tx.Where("course_id = ?", course.ID).Delete(&model.CoursePrerequisite{}).Error; err != nil {
				return err
			}
		}
		for _, target := range course.Prerequisites {
			edge := model.CoursePrerequisite{CourseID: course.ID, PrerequisiteCourseID: target}
			if err := addEdge(tx, &edge); err != nil {
				return err
			}
		}
		for _, module := range course.Modules {
			for _, lesson := range module.Lessons {
				if lesson.Prerequisites != nil {
					err := tx.Where("lesson_id = ?", lesson.ID).Delete(&model.LessonPrerequisite{}).Error
					if err != nil {
						return err
					}
				}
				for _, target := range lesson.Prerequisites {
					edge := model.LessonPrerequisite{LessonID: lesson.ID, PrerequisiteLessonID: target}
					if err := addEdge(tx, &edge); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func validateStoredPrerequisites(tx *gorm.DB) error {
	for _, graph := range []struct{ table, source, target string }{
		{"course_prerequisites", "course_id", "prerequisite_course_id"},
		{"lesson_prerequisites", "lesson_id", "prerequisite_lesson_id"},
	} {
		query := fmt.Sprintf(`
			WITH RECURSIVE reachable (source, target) AS (
				SELECT %[2]s, %[3]s FROM %[1]s
				UNION
				SELECT r.source, e.%[3]s FROM reachable r JOIN %[1]s e ON e.%[2]s = r.target
			)
			SELECT EXISTS (SELECT 1 FROM reachable WHERE source = target)
		`, graph.table, graph.source, graph.target)
		var cycle bool
		if err := tx.Raw(query).Scan(&cycle).Error; err != nil {
			return err
		}
		if cycle {
			return fmt.Errorf("prerequisite cycle in %s", graph.table)
		}
	}
	return nil
}

func addEdge(tx *gorm.DB, row any) error {
	return tx.Omit(clause.Associations).Clauses(clause.OnConflict{DoNothing: true}).Create(row).Error
}

func preserveAlias(tx *gorm.DB, item Entry, table, aliases, owner string) error {
	var previous, aliasOwner string
	if err := tx.Table(aliases).Select(owner).Where("slug = ?", item.Slug).Scan(&aliasOwner).Error; err != nil {
		return err
	}
	if aliasOwner != "" && aliasOwner != item.ID {
		return fmt.Errorf("slug %q is reserved by an existing alias", item.Slug)
	}
	if err := tx.Table(table).Select("slug").Where("id = ?", item.ID).Scan(&previous).Error; err != nil {
		return err
	}
	if previous == "" || previous == item.Slug {
		return nil
	}
	row := map[string]any{"slug": previous, owner: item.ID}
	return tx.Table(aliases).Clauses(clause.OnConflict{DoNothing: true}).Create(row).Error
}

func identity(id string) base.Model {
	return base.Model{BaseID: base.BaseID{ID: id}}
}

func saveEntity(tx *gorm.DB, entity any, updates ...string) error {
	return upsert(tx, entity, []string{"id"}, append(updates, "updated_at")...)
}

func upsert(tx *gorm.DB, row any, keys []string, updates ...string) error {
	columns := make([]clause.Column, 0, len(keys))
	for _, key := range keys {
		columns = append(columns, clause.Column{Name: key})
	}
	return tx.Omit(clause.Associations).Clauses(clause.OnConflict{
		Columns: columns, DoUpdates: clause.AssignmentColumns(updates),
	}).Create(row).Error
}
