package repo

import (
	"context"
	"database/sql"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"aipath/backend/internal/catalog/dto"
)

const (
	pathCourseLimit    = 500
	courseModuleLimit  = 200
	courseLessonLimit  = 2000
	lessonExampleLimit = 100
)

const (
	summaryFields = "n.id, n.slug, t.title, t.summary, t.locale AS resolved_locale"
	pathFields    = summaryFields + ", n.domain_id"
	courseFields  = summaryFields + ", n.domain_id, n.level"
	lessonFields  = summaryFields + ", n.estimated_minutes, n.content_version"
	exampleFields = "n.id, n.lesson_id, n.type, n.category, t.title, t.body, t.locale AS resolved_locale"

	domainAncestors = "JOIN domains d ON d.id = n.domain_id AND d.status = 'published'"
	moduleAncestors = `
		JOIN courses c ON c.id = n.course_id AND c.status = 'published'
		JOIN domains d ON d.id = c.domain_id AND d.status = 'published'`
	lessonAncestors = `
		JOIN modules m ON m.id = n.module_id AND m.status = 'published'
		JOIN courses c ON c.id = m.course_id AND c.status = 'published'
		JOIN domains d ON d.id = c.domain_id AND d.status = 'published'`
	exampleAncestors = `
		JOIN lessons l ON l.id = n.lesson_id AND l.status = 'published'
		JOIN modules m ON m.id = l.module_id AND m.status = 'published'
		JOIN courses c ON c.id = m.course_id AND c.status = 'published'
		JOIN domains d ON d.id = c.domain_id AND d.status = 'published'`
)

// ErrDetailTooLarge indicates that an entire detail response exceeds its public size limit.
var ErrDetailTooLarge = errors.New("catalog detail size exceeded")

// Public reads localized, currently published DTOs from PostgreSQL.
type Public struct {
	db *gorm.DB
}

func NewPublic(db *gorm.DB) *Public {
	return &Public{db: db}
}

func (r *Public) Domains(ctx context.Context, q dto.ListQuery) (dto.Page[dto.LocalizedSummary], error) {
	query := visible(r.db.WithContext(ctx), "domains", "", "domain_translations", "domain_id", q.Locale).
		Select(summaryFields)
	return page[dto.LocalizedSummary](query, q)
}

func (r *Public) Domain(ctx context.Context, id dto.Identifier, locale string) (dto.LocalizedSummary, error) {
	query := visible(r.db.WithContext(ctx), "domains", "", "domain_translations", "domain_id", locale).
		Select(summaryFields)
	query = byIdentifier(query, id, "domain_slug_aliases", "domain_id")
	return one[dto.LocalizedSummary](query)
}

func (r *Public) Paths(ctx context.Context, q dto.ListQuery) (dto.Page[dto.Path], error) {
	query := visible(r.db.WithContext(ctx), "learning_paths", domainAncestors,
		"learning_path_translations", "path_id", q.Locale).Select(pathFields)
	if q.DomainID != "" {
		query = query.Where("n.domain_id = ?", q.DomainID)
	}

	return page[dto.Path](query, q)
}

func (r *Public) Path(ctx context.Context, id dto.Identifier, locale string) (dto.PathDetail, error) {
	var detail dto.PathDetail
	err := snapshot(r.db.WithContext(ctx), func(tx *gorm.DB) error {
		query := visible(tx, "learning_paths", domainAncestors, "learning_path_translations", "path_id", locale).
			Select(pathFields)
		path, err := one[dto.Path](byIdentifier(query, id, "learning_path_slug_aliases", "path_id"))
		if err != nil {
			return err
		}

		courseQuery := visible(tx, "courses", domainAncestors, "course_translations", "course_id", locale).
			Joins("JOIN learning_path_courses pc ON pc.course_id = n.id").
			Where("pc.path_id = ?", path.ID).Select(courseFields).Order("pc.sort_order, n.id")
		courses, err := bounded[dto.Course](courseQuery, pathCourseLimit)
		detail = dto.PathDetail{Path: path, Courses: courses}
		return err
	})
	return detail, err
}

func (r *Public) Courses(ctx context.Context, q dto.ListQuery) (dto.Page[dto.Course], error) {
	query := visible(r.db.WithContext(ctx), "courses", domainAncestors, "course_translations", "course_id", q.Locale).
		Select(courseFields)
	if q.DomainID != "" {
		query = query.Where("n.domain_id = ?", q.DomainID)
	}
	if q.Level != "" {
		query = query.Where("n.level = ?", q.Level)
	}
	if q.PathID != "" {
		query = query.Where(`
			EXISTS (
				SELECT 1 FROM learning_path_courses pc
				JOIN learning_paths p ON p.id = pc.path_id AND p.status = 'published'
				JOIN domains pd ON pd.id = p.domain_id AND pd.status = 'published'
				WHERE pc.course_id = n.id AND pc.path_id = ?
			)`, q.PathID)
	}

	return page[dto.Course](query, q)
}

func (r *Public) Course(ctx context.Context, id dto.Identifier, locale string) (dto.CourseDetail, error) {
	var detail dto.CourseDetail
	err := snapshot(r.db.WithContext(ctx), func(tx *gorm.DB) error {
		query := visible(tx, "courses", domainAncestors, "course_translations", "course_id", locale).
			Select(courseFields)
		course, err := one[dto.Course](byIdentifier(query, id, "course_slug_aliases", "course_id"))
		if err != nil {
			return err
		}

		modules, err := courseModules(tx, course.ID, locale)
		detail = dto.CourseDetail{Course: course, Modules: modules}
		return err
	})
	return detail, err
}

func courseModules(tx *gorm.DB, courseID, locale string) ([]dto.Module, error) {
	moduleQuery := visible(tx, "modules", moduleAncestors, "module_translations", "module_id", locale).
		Where("n.course_id = ?", courseID).Select(summaryFields).Order("n.sort_order, n.id")
	modules, err := bounded[dto.Module](moduleQuery, courseModuleLimit)
	if err != nil {
		return nil, err
	}

	moduleIDs := make([]string, 0, len(modules))
	for _, module := range modules {
		moduleIDs = append(moduleIDs, module.ID)
	}
	if len(moduleIDs) == 0 {
		return modules, nil
	}

	type lessonRow struct {
		dto.LessonSummary
		ModuleID string
	}
	lessonQuery := visible(tx, "lessons", lessonAncestors, "lesson_translations", "lesson_id", locale).
		Where("n.module_id IN ?", moduleIDs).Select(lessonFields + ", n.module_id").Order("n.sort_order, n.id")
	lessons, err := bounded[lessonRow](lessonQuery, courseLessonLimit)
	if err != nil {
		return nil, err
	}

	byModule := make(map[string][]dto.LessonSummary, len(modules))
	for _, module := range modules {
		byModule[module.ID] = []dto.LessonSummary{}
	}
	for _, lesson := range lessons {
		byModule[lesson.ModuleID] = append(byModule[lesson.ModuleID], lesson.LessonSummary)
	}
	for i := range modules {
		modules[i].Lessons = byModule[modules[i].ID]
	}

	return modules, nil
}

func (r *Public) Lesson(ctx context.Context, id, locale string) (dto.Lesson, error) {
	var lesson dto.Lesson
	err := snapshot(r.db.WithContext(ctx), func(tx *gorm.DB) error {
		query := visible(tx, "lessons", lessonAncestors, "lesson_translations", "lesson_id", locale).
			Where("n.id = ?", id).Select(lessonFields + ", n.module_id, c.id AS course_id, t.body")
		result, err := one[dto.Lesson](query)
		if err != nil {
			return err
		}

		exampleQuery := examples(tx, locale).Where("n.lesson_id = ?", id).Order("n.sort_order, n.id")
		result.Examples, err = bounded[dto.Example](exampleQuery, lessonExampleLimit)
		result.QuizIDs = []string{}
		lesson = result
		return err
	})
	return lesson, err
}

func (r *Public) Examples(ctx context.Context, q dto.ListQuery) (dto.Page[dto.Example], error) {
	query := examples(r.db.WithContext(ctx), q.Locale)
	if q.Type != "" {
		query = query.Where("n.type = ?", q.Type)
	}
	if q.Category != "" {
		query = query.Where("n.category = ?", q.Category)
	}

	return page[dto.Example](query, q)
}

func examples(db *gorm.DB, locale string) *gorm.DB {
	query := visible(db, "lesson_examples", exampleAncestors,
		"lesson_example_translations", "lesson_example_id", locale)
	return query.Select(exampleFields)
}

func visible(db *gorm.DB, table, ancestors, translations, foreignKey, locale string) *gorm.DB {
	query := db.Table(table + " AS n").Where("n.status = 'published'")
	if ancestors != "" {
		query = query.Joins(ancestors)
	}
	return translated(query, translations, foreignKey, locale)
}

func translated(query *gorm.DB, table, foreignKey, locale string) *gorm.DB {
	// These identifiers come only from the static catalog schemas above.
	return query.Joins(`
		JOIN LATERAL (
			SELECT tr.* FROM `+table+` AS tr
			WHERE tr.`+foreignKey+` = n.id AND tr.locale IN (?, 'en')
			ORDER BY (tr.locale = 'en')
			LIMIT 1
		) t ON true`, locale)
}

func byIdentifier(query *gorm.DB, id dto.Identifier, aliases, foreignKey string) *gorm.DB {
	if id.IsID {
		return query.Where("n.id = ?", id.Value)
	}
	// A current slug takes precedence over a historical alias.
	return query.Where("n.slug = ? OR n.id = (SELECT "+foreignKey+" FROM "+aliases+" WHERE slug = ?)",
		id.Value, id.Value).Order(clause.OrderBy{
		Expression: clause.Expr{SQL: "CASE WHEN n.slug = ? THEN 0 ELSE 1 END, n.id", Vars: []any{id.Value}},
	})
}

func snapshot(db *gorm.DB, read func(*gorm.DB) error) error {
	return db.Transaction(read, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
}

func one[T any](query *gorm.DB) (T, error) {
	var item T
	result := query.Limit(1).Find(&item)
	if result.Error == nil && result.RowsAffected == 0 {
		return item, gorm.ErrRecordNotFound
	}
	return item, result.Error
}

func bounded[T any](query *gorm.DB, limit int) ([]T, error) {
	items := []T{}
	result := query.Limit(limit + 1).Find(&items)
	if result.Error != nil {
		return nil, result.Error
	}
	if len(items) > limit {
		return nil, ErrDetailTooLarge
	}
	return items, nil
}

func page[T any](query *gorm.DB, q dto.ListQuery) (dto.Page[T], error) {
	items := []T{}
	offset := (q.Page - 1) * q.Limit
	result := query.Order("n.sort_order, n.id").Offset(offset).Limit(q.Limit + 1).Find(&items)
	if result.Error != nil {
		return dto.Page[T]{}, result.Error
	}
	hasMore := len(items) > q.Limit
	if hasMore {
		items = items[:q.Limit]
	}
	return dto.Page[T]{Items: items, Page: q.Page, Limit: q.Limit, HasMore: hasMore}, nil
}
