package repo

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"aipath/backend/internal/learning/dto"
)

var ErrNotPublished = errors.New("learning resource is not published")

// LearningStateRepository persists learner progress, follows, and bookmarks.
type LearningStateRepository struct {
	db *gorm.DB
}

// NewLearningStateRepository creates a PostgreSQL-backed learning-state repository.
func NewLearningStateRepository(db *gorm.DB) *LearningStateRepository {
	return &LearningStateRepository{db: db}
}

func (r *LearningStateRepository) FollowPath(ctx context.Context, userID, pathID string) error {
	result := r.db.WithContext(ctx).Exec(`
		INSERT INTO user_learning_paths (user_id, path_id, followed_at)
		SELECT ?, p.id, NOW() FROM learning_paths p
		JOIN domains d ON d.id = p.domain_id AND d.status = 'published'
		WHERE p.id = ? AND p.status = 'published'
		ON CONFLICT (user_id, path_id) DO UPDATE
		SET followed_at = user_learning_paths.followed_at`, userID, pathID)
	return requirePublishedWrite(result)
}

func (r *LearningStateRepository) UnfollowPath(ctx context.Context, userID, pathID string) error {
	return r.db.WithContext(ctx).Exec(
		"DELETE FROM user_learning_paths WHERE user_id = ? AND path_id = ?", userID, pathID,
	).Error
}

func (r *LearningStateRepository) OpenLesson(ctx context.Context, userID, lessonID string) error {
	result := r.db.WithContext(ctx).Exec(`
		INSERT INTO lesson_progress (user_id, lesson_id, first_opened_at, last_opened_at)
		SELECT ?, l.id, NOW(), NOW() FROM lessons l
		JOIN modules m ON m.id = l.module_id AND m.status = 'published'
		JOIN courses c ON c.id = m.course_id AND c.status = 'published'
		JOIN domains d ON d.id = c.domain_id AND d.status = 'published'
		WHERE l.id = ? AND l.status = 'published'
		ON CONFLICT (user_id, lesson_id) DO UPDATE SET last_opened_at = EXCLUDED.last_opened_at`, userID, lessonID)
	return requirePublishedWrite(result)
}

func (r *LearningStateRepository) CompleteLesson(ctx context.Context, userID, lessonID string) error {
	result := r.db.WithContext(ctx).Exec(`
		INSERT INTO lesson_progress (user_id, lesson_id, first_opened_at, last_opened_at, completed_at)
		SELECT ?, l.id, NOW(), NOW(), NOW() FROM lessons l
		JOIN modules m ON m.id = l.module_id AND m.status = 'published'
		JOIN courses c ON c.id = m.course_id AND c.status = 'published'
		JOIN domains d ON d.id = c.domain_id AND d.status = 'published'
		WHERE l.id = ? AND l.status = 'published'
		ON CONFLICT (user_id, lesson_id) DO UPDATE SET
			last_opened_at = EXCLUDED.last_opened_at,
			completed_at = COALESCE(lesson_progress.completed_at, EXCLUDED.completed_at)`, userID, lessonID)
	return requirePublishedWrite(result)
}

func (r *LearningStateRepository) AddBookmark(ctx context.Context, userID, lessonID string) error {
	result := r.db.WithContext(ctx).Exec(`
		INSERT INTO bookmarks (user_id, lesson_id, created_at)
		SELECT ?, l.id, NOW() FROM lessons l
		JOIN modules m ON m.id = l.module_id AND m.status = 'published'
		JOIN courses c ON c.id = m.course_id AND c.status = 'published'
		JOIN domains d ON d.id = c.domain_id AND d.status = 'published'
		WHERE l.id = ? AND l.status = 'published'
		ON CONFLICT (user_id, lesson_id) DO UPDATE
		SET created_at = bookmarks.created_at`, userID, lessonID)
	return requirePublishedWrite(result)
}

func (r *LearningStateRepository) RemoveBookmark(ctx context.Context, userID, lessonID string) error {
	return r.db.WithContext(ctx).Exec(
		"DELETE FROM bookmarks WHERE user_id = ? AND lesson_id = ?", userID, lessonID,
	).Error
}

func (r *LearningStateRepository) LessonState(ctx context.Context, userID, lessonID string) (dto.LessonState, error) {
	var state dto.LessonState
	result := r.db.WithContext(ctx).Raw(`
		SELECT l.id AS lesson_id, lp.first_opened_at, lp.last_opened_at, lp.completed_at,
			(b.user_id IS NOT NULL) AS bookmarked
		FROM lessons l
		JOIN modules m ON m.id = l.module_id AND m.status = 'published'
		JOIN courses c ON c.id = m.course_id AND c.status = 'published'
		JOIN domains d ON d.id = c.domain_id AND d.status = 'published'
		LEFT JOIN lesson_progress lp ON lp.lesson_id = l.id AND lp.user_id = ?
		LEFT JOIN bookmarks b ON b.lesson_id = l.id AND b.user_id = ?
		WHERE l.id = ? AND l.status = 'published'`, userID, userID, lessonID).Scan(&state)
	if result.Error != nil {
		return state, result.Error
	}
	if result.RowsAffected == 0 {
		return state, ErrNotPublished
	}
	return state, nil
}

func (r *LearningStateRepository) Progress(
	ctx context.Context, userID, scope, scopeID string,
) (dto.ProgressSummary, error) {
	published, err := r.isScopePublished(ctx, scope, scopeID)
	if err != nil {
		return dto.ProgressSummary{}, err
	}
	if !published {
		return dto.ProgressSummary{}, ErrNotPublished
	}

	query := courseProgressSQL
	if scope == "path" {
		query = pathProgressSQL
	}
	result := dto.ProgressSummary{ScopeType: scope, ScopeID: scopeID}
	err = r.db.WithContext(ctx).Raw(query, userID, scopeID).Scan(&result).Error
	return result, err
}

func (r *LearningStateRepository) isScopePublished(ctx context.Context, scope, scopeID string) (bool, error) {
	var published bool
	query := `SELECT EXISTS (
		SELECT 1 FROM courses c JOIN domains d ON d.id = c.domain_id AND d.status = 'published'
		WHERE c.id = ? AND c.status = 'published')`
	if scope == "path" {
		query = `SELECT EXISTS (
			SELECT 1 FROM learning_paths p JOIN domains d ON d.id = p.domain_id AND d.status = 'published'
			WHERE p.id = ? AND p.status = 'published')`
	}
	err := r.db.WithContext(ctx).Raw(query, scopeID).Scan(&published).Error
	return published, err
}

func (r *LearningStateRepository) FollowedPaths(
	ctx context.Context, userID, locale string, page, limit int,
) (dto.Page[dto.FollowedPath], error) {
	items := []dto.FollowedPath{}
	result := r.db.WithContext(ctx).Raw(`
		SELECT p.id, p.slug, p.domain_id, t.title, t.summary, t.locale AS resolved_locale, up.followed_at
		FROM user_learning_paths up
		JOIN learning_paths p ON p.id = up.path_id AND p.status = 'published'
		JOIN domains d ON d.id = p.domain_id AND d.status = 'published'
		JOIN LATERAL (
			SELECT tr.* FROM learning_path_translations tr
			WHERE tr.path_id = p.id AND tr.locale IN (?, 'en')
			ORDER BY (tr.locale = 'en') LIMIT 1
		) t ON true
		WHERE up.user_id = ?
		ORDER BY up.followed_at DESC, p.id
		OFFSET ? LIMIT ?`, locale, userID, (page-1)*limit, limit+1).Scan(&items)
	return buildPage(items, page, limit), result.Error
}

func (r *LearningStateRepository) Bookmarks(
	ctx context.Context, userID, locale string, page, limit int,
) (dto.Page[dto.Bookmark], error) {
	items := []dto.Bookmark{}
	result := r.db.WithContext(ctx).Raw(`
		SELECT l.id AS lesson_id, c.id AS course_id, l.slug, t.title, t.summary,
			t.locale AS resolved_locale, b.created_at
		FROM bookmarks b
		JOIN lessons l ON l.id = b.lesson_id AND l.status = 'published'
		JOIN modules m ON m.id = l.module_id AND m.status = 'published'
		JOIN courses c ON c.id = m.course_id AND c.status = 'published'
		JOIN domains d ON d.id = c.domain_id AND d.status = 'published'
		JOIN LATERAL (
			SELECT tr.* FROM lesson_translations tr
			WHERE tr.lesson_id = l.id AND tr.locale IN (?, 'en')
			ORDER BY (tr.locale = 'en') LIMIT 1
		) t ON true
		WHERE b.user_id = ?
		ORDER BY b.created_at DESC, l.id
		OFFSET ? LIMIT ?`, locale, userID, (page-1)*limit, limit+1).Scan(&items)
	return buildPage(items, page, limit), result.Error
}

func requirePublishedWrite(result *gorm.DB) error {
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotPublished
	}
	return nil
}

func buildPage[T any](items []T, page, limit int) dto.Page[T] {
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	return dto.Page[T]{Items: items, Page: page, Limit: limit, HasMore: hasMore}
}

const courseProgressSQL = `
	WITH visible_lessons AS (
		SELECT l.id FROM lessons l
		JOIN modules m ON m.id = l.module_id AND m.status = 'published'
		JOIN courses c ON c.id = m.course_id AND c.status = 'published'
		JOIN domains d ON d.id = c.domain_id AND d.status = 'published'
		WHERE c.id = $2 AND l.status = 'published'
	)
	SELECT COUNT(lp.completed_at) AS completed_count, COUNT(v.id) AS total_count,
		(SELECT p.lesson_id FROM lesson_progress p JOIN visible_lessons x ON x.id = p.lesson_id
		 WHERE p.user_id = $1 ORDER BY p.last_opened_at DESC, p.lesson_id LIMIT 1) AS resume_lesson_id
	FROM visible_lessons v LEFT JOIN lesson_progress lp ON lp.lesson_id = v.id AND lp.user_id = $1`

const pathProgressSQL = `
	WITH visible_lessons AS (
		SELECT DISTINCT l.id FROM learning_path_courses pc
		JOIN learning_paths p ON p.id = pc.path_id AND p.status = 'published'
		JOIN courses c ON c.id = pc.course_id AND c.status = 'published'
		JOIN domains d ON d.id = c.domain_id AND d.status = 'published'
		JOIN modules m ON m.course_id = c.id AND m.status = 'published'
		JOIN lessons l ON l.module_id = m.id AND l.status = 'published'
		WHERE p.id = $2
	)
	SELECT COUNT(lp.completed_at) AS completed_count, COUNT(v.id) AS total_count,
		(SELECT p.lesson_id FROM lesson_progress p JOIN visible_lessons x ON x.id = p.lesson_id
		 WHERE p.user_id = $1 ORDER BY p.last_opened_at DESC, p.lesson_id LIMIT 1) AS resume_lesson_id
	FROM visible_lessons v LEFT JOIN lesson_progress lp ON lp.lesson_id = v.id AND lp.user_id = $1`
