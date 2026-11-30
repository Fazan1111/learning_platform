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

// PublicCatalogRepository reads localized, currently published catalog data from PostgreSQL.
type PublicCatalogRepository struct {
	db *gorm.DB
}

// NewPublicCatalogRepository creates a PostgreSQL-backed public catalog repository.
func NewPublicCatalogRepository(db *gorm.DB) *PublicCatalogRepository {
	return &PublicCatalogRepository{db: db}
}

func (repository *PublicCatalogRepository) Domains(
	ctx context.Context, listQuery dto.ListQuery,
) (dto.Page[dto.LocalizedSummary], error) {
	query := publishedLocalizedQuery(repository.db.WithContext(ctx), "domains", "", "domain_translations",
		"domain_id", listQuery.Locale).
		Select(summaryFields)
	return findPage[dto.LocalizedSummary](query, listQuery)
}

func (repository *PublicCatalogRepository) Domain(
	ctx context.Context, identifier dto.Identifier, locale string,
) (dto.LocalizedSummary, error) {
	query := publishedLocalizedQuery(repository.db.WithContext(ctx), "domains", "", "domain_translations",
		"domain_id", locale).
		Select(summaryFields)
	query = filterByIdentifier(query, identifier, "domain_slug_aliases", "domain_id")
	return findOne[dto.LocalizedSummary](query)
}

func (repository *PublicCatalogRepository) Paths(
	ctx context.Context, listQuery dto.ListQuery,
) (dto.Page[dto.Path], error) {
	query := publishedLocalizedQuery(repository.db.WithContext(ctx), "learning_paths", domainAncestors,
		"learning_path_translations", "path_id", listQuery.Locale).Select(pathFields)
	if listQuery.DomainID != "" {
		query = query.Where("n.domain_id = ?", listQuery.DomainID)
	}

	return findPage[dto.Path](query, listQuery)
}

func (repository *PublicCatalogRepository) Path(
	ctx context.Context, identifier dto.Identifier, locale string,
) (dto.PathDetail, error) {
	var detail dto.PathDetail
	err := readSnapshot(repository.db.WithContext(ctx), func(tx *gorm.DB) error {
		query := publishedLocalizedQuery(tx, "learning_paths", domainAncestors, "learning_path_translations",
			"path_id", locale).
			Select(pathFields)
		path, err := findOne[dto.Path](filterByIdentifier(query, identifier, "learning_path_slug_aliases", "path_id"))
		if err != nil {
			return err
		}

		courseQuery := publishedLocalizedQuery(tx, "courses", domainAncestors, "course_translations", "course_id", locale).
			Joins("JOIN learning_path_courses pc ON pc.course_id = n.id").
			Where("pc.path_id = ?", path.ID).Select(courseFields).Order("pc.sort_order, n.id")
		courses, err := findBounded[dto.Course](courseQuery, pathCourseLimit)
		detail = dto.PathDetail{Path: path, Courses: courses}
		return err
	})
	return detail, err
}

func (repository *PublicCatalogRepository) Courses(
	ctx context.Context, listQuery dto.ListQuery,
) (dto.Page[dto.Course], error) {
	query := publishedLocalizedQuery(repository.db.WithContext(ctx), "courses", domainAncestors,
		"course_translations", "course_id", listQuery.Locale).
		Select(courseFields)
	if listQuery.DomainID != "" {
		query = query.Where("n.domain_id = ?", listQuery.DomainID)
	}
	if listQuery.Level != "" {
		query = query.Where("n.level = ?", listQuery.Level)
	}
	if listQuery.PathID != "" {
		query = query.Where(`
			EXISTS (
				SELECT 1 FROM learning_path_courses pc
				JOIN learning_paths p ON p.id = pc.path_id AND p.status = 'published'
				JOIN domains pd ON pd.id = p.domain_id AND pd.status = 'published'
				WHERE pc.course_id = n.id AND pc.path_id = ?
			)`, listQuery.PathID)
	}

	return findPage[dto.Course](query, listQuery)
}

func (repository *PublicCatalogRepository) Course(
	ctx context.Context, identifier dto.Identifier, locale string,
) (dto.CourseDetail, error) {
	var detail dto.CourseDetail
	err := readSnapshot(repository.db.WithContext(ctx), func(tx *gorm.DB) error {
		query := publishedLocalizedQuery(tx, "courses", domainAncestors, "course_translations", "course_id", locale).
			Select(courseFields)
		course, err := findOne[dto.Course](filterByIdentifier(query, identifier, "course_slug_aliases", "course_id"))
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
	moduleQuery := publishedLocalizedQuery(tx, "modules", moduleAncestors, "module_translations", "module_id", locale).
		Where("n.course_id = ?", courseID).Select(summaryFields).Order("n.sort_order, n.id")
	modules, err := findBounded[dto.Module](moduleQuery, courseModuleLimit)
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
	lessonQuery := publishedLocalizedQuery(tx, "lessons", lessonAncestors, "lesson_translations", "lesson_id", locale).
		Where("n.module_id IN ?", moduleIDs).Select(lessonFields + ", n.module_id").Order("n.sort_order, n.id")
	lessons, err := findBounded[lessonRow](lessonQuery, courseLessonLimit)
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

func (repository *PublicCatalogRepository) Lesson(ctx context.Context, lessonID, locale string) (dto.Lesson, error) {
	var lesson dto.Lesson
	err := readSnapshot(repository.db.WithContext(ctx), func(tx *gorm.DB) error {
		query := publishedLocalizedQuery(tx, "lessons", lessonAncestors, "lesson_translations", "lesson_id", locale).
			Where("n.id = ?", lessonID).Select(lessonFields + ", n.module_id, c.id AS course_id, t.body")
		result, err := findOne[dto.Lesson](query)
		if err != nil {
			return err
		}

		exampleQuery := publishedExamplesQuery(tx, locale).Where("n.lesson_id = ?", lessonID).
			Order("n.sort_order, n.id")
		result.Examples, err = findBounded[dto.Example](exampleQuery, lessonExampleLimit)
		result.QuizIDs = []string{}
		lesson = result
		return err
	})
	return lesson, err
}

func (repository *PublicCatalogRepository) Examples(
	ctx context.Context, listQuery dto.ListQuery,
) (dto.Page[dto.Example], error) {
	query := publishedExamplesQuery(repository.db.WithContext(ctx), listQuery.Locale)
	if listQuery.Type != "" {
		query = query.Where("n.type = ?", listQuery.Type)
	}
	if listQuery.Category != "" {
		query = query.Where("n.category = ?", listQuery.Category)
	}

	return findPage[dto.Example](query, listQuery)
}

func publishedExamplesQuery(db *gorm.DB, locale string) *gorm.DB {
	query := publishedLocalizedQuery(db, "lesson_examples", exampleAncestors,
		"lesson_example_translations", "lesson_example_id", locale)
	return query.Select(exampleFields)
}

func publishedLocalizedQuery(db *gorm.DB, table, ancestors, translations, foreignKey, locale string) *gorm.DB {
	query := db.Table(table + " AS n").Where("n.status = 'published'")
	if ancestors != "" {
		query = query.Joins(ancestors)
	}
	return joinPreferredTranslation(query, translations, foreignKey, locale)
}

func joinPreferredTranslation(query *gorm.DB, table, foreignKey, locale string) *gorm.DB {
	// These identifiers come only from the static catalog schemas above.
	return query.Joins(`
		JOIN LATERAL (
			SELECT tr.* FROM `+table+` AS tr
			WHERE tr.`+foreignKey+` = n.id AND tr.locale IN (?, 'en')
			ORDER BY (tr.locale = 'en')
			LIMIT 1
		) t ON true`, locale)
}

func filterByIdentifier(query *gorm.DB, identifier dto.Identifier, aliases, foreignKey string) *gorm.DB {
	if identifier.IsID {
		return query.Where("n.id = ?", identifier.Value)
	}
	// A current slug takes precedence over a historical alias.
	return query.Where("n.slug = ? OR n.id = (SELECT "+foreignKey+" FROM "+aliases+" WHERE slug = ?)",
		identifier.Value, identifier.Value).Order(clause.OrderBy{
		Expression: clause.Expr{
			SQL: "CASE WHEN n.slug = ? THEN 0 ELSE 1 END, n.id", Vars: []any{identifier.Value},
		},
	})
}

func readSnapshot(db *gorm.DB, readData func(*gorm.DB) error) error {
	return db.Transaction(readData, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
}

func findOne[T any](query *gorm.DB) (T, error) {
	var item T
	result := query.Limit(1).Find(&item)
	if result.Error == nil && result.RowsAffected == 0 {
		return item, gorm.ErrRecordNotFound
	}
	return item, result.Error
}

func findBounded[T any](query *gorm.DB, limit int) ([]T, error) {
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

func findPage[T any](query *gorm.DB, listQuery dto.ListQuery) (dto.Page[T], error) {
	items := []T{}
	offset := (listQuery.Page - 1) * listQuery.Limit
	result := query.Order("n.sort_order, n.id").Offset(offset).Limit(listQuery.Limit + 1).Find(&items)
	if result.Error != nil {
		return dto.Page[T]{}, result.Error
	}
	hasMore := len(items) > listQuery.Limit
	if hasMore {
		items = items[:listQuery.Limit]
	}
	return dto.Page[T]{
		Items: items, Page: listQuery.Page, Limit: listQuery.Limit, HasMore: hasMore,
	}, nil
}
