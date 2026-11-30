package integration

import (
	"context"
	"testing"

	"gorm.io/gorm"

	learningrepo "aipath/backend/internal/learning/repo"
	learningservice "aipath/backend/internal/learning/service"
)

func testLearnerState(t *testing.T, ctx context.Context, orm *gorm.DB) {
	t.Helper()
	const (
		userA  = "00000000-0000-0000-0000-000000000101"
		userB  = "00000000-0000-0000-0000-000000000102"
		lesson = "00000000-0000-0000-0000-000000000008"
		course = "00000000-0000-0000-0000-000000000005"
		pathA  = "00000000-0000-0000-0000-000000000003"
		pathB  = "00000000-0000-0000-0000-000000000004"
	)
	if err := orm.WithContext(ctx).Exec(`
		INSERT INTO users (id, normalized_email, display_name, email_verified_at, locale, status) VALUES
			(?, 'learner-a@example.test', 'Learner A', NOW(), 'en', 'active'),
			(?, 'learner-b@example.test', 'Learner B', NOW(), 'km', 'active')`, userA, userB).Error; err != nil {
		t.Fatal(err)
	}
	learningStateRepository := learningrepo.NewLearningStateRepository(orm)
	state := learningservice.NewLearningStateService(learningStateRepository)
	for _, pathID := range []string{pathA, pathB} {
		if err := state.FollowPath(ctx, userA, pathID); err != nil {
			t.Fatal(err)
		}
	}
	if err := state.FollowPath(ctx, userA, pathA); err != nil {
		t.Fatalf("repeated follow was not idempotent: %v", err)
	}
	if err := state.OpenLesson(ctx, userA, lesson); err != nil {
		t.Fatal(err)
	}
	if err := state.CompleteLesson(ctx, userA, lesson); err != nil {
		t.Fatal(err)
	}
	if err := state.CompleteLesson(ctx, userA, lesson); err != nil {
		t.Fatalf("repeated completion was not idempotent: %v", err)
	}
	if err := state.AddBookmark(ctx, userA, lesson); err != nil {
		t.Fatal(err)
	}

	for _, pathID := range []string{pathA, pathB} {
		progress, err := state.Progress(ctx, userA, "path", pathID)
		if err != nil || progress.CompletedCount != 1 || progress.TotalCount != 1 || progress.Percentage != 100 {
			t.Fatalf("shared-course path progress = %+v, error = %v", progress, err)
		}
	}
	other, err := state.Progress(ctx, userB, "course", course)
	if err != nil || other.CompletedCount != 0 || other.TotalCount != 1 {
		t.Fatalf("other learner progress leaked or failed: %+v, error = %v", other, err)
	}
	bookmarks, err := state.Bookmarks(ctx, userA, "ar", 1, 20)
	if err != nil || len(bookmarks.Items) != 1 || bookmarks.Items[0].LessonID != lesson {
		t.Fatalf("bookmarks = %+v, error = %v", bookmarks, err)
	}
	if err := state.UnfollowPath(ctx, userA, pathA); err != nil {
		t.Fatal(err)
	}
	progress, err := state.Progress(ctx, userA, "path", pathB)
	if err != nil || progress.CompletedCount != 1 {
		t.Fatalf("unfollow removed shared progress: %+v, error = %v", progress, err)
	}
}
