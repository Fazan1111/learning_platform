package service

import (
	"context"
	"errors"

	"aipath/backend/internal/learning/dto"
	learningRepo "aipath/backend/internal/learning/repo"
)

var (
	ErrInvalidQuery = errors.New("invalid learning query")
	ErrNotPublished = learningRepo.ErrNotPublished
)

// LearningStateRepository defines the persistence operations required by learner-state use cases.
type LearningStateRepository interface {
	FollowPath(context.Context, string, string) error
	UnfollowPath(context.Context, string, string) error
	OpenLesson(context.Context, string, string) error
	CompleteLesson(context.Context, string, string) error
	AddBookmark(context.Context, string, string) error
	RemoveBookmark(context.Context, string, string) error
	LessonState(context.Context, string, string) (dto.LessonState, error)
	Progress(context.Context, string, string, string) (dto.ProgressSummary, error)
	FollowedPaths(context.Context, string, string, int, int) (dto.Page[dto.FollowedPath], error)
	Bookmarks(context.Context, string, string, int, int) (dto.Page[dto.Bookmark], error)
}

// LearningStateService defines learner progress, follow, and bookmark use cases.
type LearningStateService interface {
	FollowPath(context.Context, string, string) error
	UnfollowPath(context.Context, string, string) error
	OpenLesson(context.Context, string, string) error
	CompleteLesson(context.Context, string, string) error
	AddBookmark(context.Context, string, string) error
	RemoveBookmark(context.Context, string, string) error
	LessonState(context.Context, string, string) (dto.LessonState, error)
	Progress(context.Context, string, string, string) (dto.ProgressSummary, error)
	FollowedPaths(context.Context, string, string, int, int) (dto.Page[dto.FollowedPath], error)
	Bookmarks(context.Context, string, string, int, int) (dto.Page[dto.Bookmark], error)
}

type learningStateService struct {
	repository LearningStateRepository
}

var _ LearningStateService = (*learningStateService)(nil)

// NewLearningStateService constructs the learner-state service.
func NewLearningStateService(repository LearningStateRepository) LearningStateService {
	return &learningStateService{repository: repository}
}

func (s *learningStateService) FollowPath(ctx context.Context, userID, pathID string) error {
	return s.repository.FollowPath(ctx, userID, pathID)
}

func (s *learningStateService) UnfollowPath(ctx context.Context, userID, pathID string) error {
	return s.repository.UnfollowPath(ctx, userID, pathID)
}

func (s *learningStateService) OpenLesson(ctx context.Context, userID, lessonID string) error {
	return s.repository.OpenLesson(ctx, userID, lessonID)
}

func (s *learningStateService) CompleteLesson(ctx context.Context, userID, lessonID string) error {
	return s.repository.CompleteLesson(ctx, userID, lessonID)
}

func (s *learningStateService) AddBookmark(ctx context.Context, userID, lessonID string) error {
	return s.repository.AddBookmark(ctx, userID, lessonID)
}

func (s *learningStateService) RemoveBookmark(ctx context.Context, userID, lessonID string) error {
	return s.repository.RemoveBookmark(ctx, userID, lessonID)
}

func (s *learningStateService) LessonState(
	ctx context.Context, userID, lessonID string,
) (dto.LessonState, error) {
	return s.repository.LessonState(ctx, userID, lessonID)
}

func (s *learningStateService) Progress(
	ctx context.Context, userID, scope, scopeID string,
) (dto.ProgressSummary, error) {
	result, err := s.repository.Progress(ctx, userID, scope, scopeID)
	if err == nil && result.TotalCount > 0 {
		result.Percentage = int(result.CompletedCount * 100 / result.TotalCount)
	}
	return result, err
}

func (s *learningStateService) FollowedPaths(
	ctx context.Context, userID, locale string, page, limit int,
) (dto.Page[dto.FollowedPath], error) {
	return s.repository.FollowedPaths(ctx, userID, locale, page, limit)
}

func (s *learningStateService) Bookmarks(
	ctx context.Context, userID, locale string, page, limit int,
) (dto.Page[dto.Bookmark], error) {
	return s.repository.Bookmarks(ctx, userID, locale, page, limit)
}
