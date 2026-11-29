package service

import (
	"context"
	"errors"

	"aipath/backend/internal/learning/dto"
	"aipath/backend/internal/learning/repo"
)

var ErrInvalidQuery = errors.New("invalid learning query")

type State struct {
	repository *repo.State
}

func NewState(repository *repo.State) *State { return &State{repository: repository} }

func (s *State) FollowPath(ctx context.Context, userID, pathID string) error {
	return s.repository.FollowPath(ctx, userID, pathID)
}

func (s *State) UnfollowPath(ctx context.Context, userID, pathID string) error {
	return s.repository.UnfollowPath(ctx, userID, pathID)
}

func (s *State) OpenLesson(ctx context.Context, userID, lessonID string) error {
	return s.repository.OpenLesson(ctx, userID, lessonID)
}

func (s *State) CompleteLesson(ctx context.Context, userID, lessonID string) error {
	return s.repository.CompleteLesson(ctx, userID, lessonID)
}

func (s *State) AddBookmark(ctx context.Context, userID, lessonID string) error {
	return s.repository.AddBookmark(ctx, userID, lessonID)
}

func (s *State) RemoveBookmark(ctx context.Context, userID, lessonID string) error {
	return s.repository.RemoveBookmark(ctx, userID, lessonID)
}

func (s *State) LessonState(ctx context.Context, userID, lessonID string) (dto.LessonState, error) {
	return s.repository.LessonState(ctx, userID, lessonID)
}

func (s *State) Progress(ctx context.Context, userID, scope, scopeID string) (dto.ProgressSummary, error) {
	result, err := s.repository.Progress(ctx, userID, scope, scopeID)
	if err == nil && result.TotalCount > 0 {
		result.Percentage = int(result.CompletedCount * 100 / result.TotalCount)
	}
	return result, err
}

func (s *State) FollowedPaths(
	ctx context.Context, userID, locale string, page, limit int,
) (dto.Page[dto.FollowedPath], error) {
	return s.repository.FollowedPaths(ctx, userID, locale, page, limit)
}

func (s *State) Bookmarks(
	ctx context.Context, userID, locale string, page, limit int,
) (dto.Page[dto.Bookmark], error) {
	return s.repository.Bookmarks(ctx, userID, locale, page, limit)
}
