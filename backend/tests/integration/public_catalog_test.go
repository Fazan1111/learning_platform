package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gorm.io/gorm"

	"aipath/backend/internal/catalog/dto"
	"aipath/backend/routers"
)

func testPublishedCatalog(t *testing.T, ctx context.Context, orm *gorm.DB) {
	t.Helper()
	if err := orm.WithContext(ctx).Exec(`
		UPDATE domains SET status = 'published'
		WHERE id IN ('00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000002');
		UPDATE learning_paths SET status = 'published';
		UPDATE courses SET status = 'published';
		INSERT INTO domain_translations (domain_id, locale, title, summary) VALUES
		  ('00000000-0000-0000-0000-000000000001', 'en', 'Domain A', 'A summary'),
		  ('00000000-0000-0000-0000-000000000002', 'en', 'Domain B', 'B summary');
		INSERT INTO learning_path_translations (path_id, locale, title, summary) VALUES
		  ('00000000-0000-0000-0000-000000000003', 'en', 'Path A', 'A path'),
		  ('00000000-0000-0000-0000-000000000004', 'en', 'Path B', 'B path');
		INSERT INTO course_translations (course_id, locale, title, summary) VALUES
		  ('00000000-0000-0000-0000-000000000005', 'en', 'SQL course', 'SQL summary');
		INSERT INTO course_slug_aliases (slug, course_id) VALUES
		  ('former-sql', '00000000-0000-0000-0000-000000000005');
		INSERT INTO modules (id, course_id, slug, status, sort_order) VALUES
		  ('00000000-0000-0000-0000-000000000006', '00000000-0000-0000-0000-000000000005',
		   'public-module', 'published', 1),
		  ('00000000-0000-0000-0000-000000000007', '00000000-0000-0000-0000-000000000005',
		   'hidden-module', 'draft', 0);
		INSERT INTO module_translations (module_id, locale, title, summary) VALUES
		  ('00000000-0000-0000-0000-000000000006', 'en', 'Public module', 'Public module summary'),
		  ('00000000-0000-0000-0000-000000000007', 'en', 'Hidden module', 'Hidden module summary');
		INSERT INTO lessons (id, module_id, slug, status, sort_order, estimated_minutes, content_version) VALUES
		  ('00000000-0000-0000-0000-000000000008', '00000000-0000-0000-0000-000000000006',
		   'public-lesson', 'published', 0, 10, 2),
		  ('00000000-0000-0000-0000-000000000009', '00000000-0000-0000-0000-000000000007',
		   'hidden-lesson', 'published', 0, 20, 1);
		INSERT INTO lesson_translations (lesson_id, locale, title, summary, body) VALUES
		  ('00000000-0000-0000-0000-000000000008', 'en', 'Public lesson', 'English summary', 'English body'),
		  ('00000000-0000-0000-0000-000000000008', 'ar', 'درس', 'ملخص', 'نص'),
		  ('00000000-0000-0000-0000-000000000009', 'en', 'Hidden lesson', 'Hidden summary', 'Hidden body');
		INSERT INTO lesson_examples (id, lesson_id, type, category, sort_order, status) VALUES
		  ('00000000-0000-0000-0000-00000000000a', '00000000-0000-0000-0000-000000000008',
		   'prompt', 'sql', 0, 'published'),
		  ('00000000-0000-0000-0000-00000000000b', '00000000-0000-0000-0000-000000000009',
		   'prompt', 'sql', 0, 'published'),
		  ('00000000-0000-0000-0000-00000000000c', '00000000-0000-0000-0000-000000000008',
		   'prompt', 'sql', 1, 'archived');
		INSERT INTO lesson_example_translations (lesson_example_id, locale, title, body) VALUES
		  ('00000000-0000-0000-0000-00000000000a', 'en', 'Public example', 'Public example body'),
		  ('00000000-0000-0000-0000-00000000000b', 'en', 'Hidden example', 'Hidden example body'),
		  ('00000000-0000-0000-0000-00000000000c', 'en', 'Archived example', 'Archived example body');
	`).Error; err != nil {
		t.Fatal(err)
	}

	ok := func(context.Context) error { return nil }
	router, err := routers.NewRouter(false, ok, ok, routers.ModuleDependencies{Database: orm})
	if err != nil {
		t.Fatal(err)
	}

	get := func(path string, status int, target any) {
		t.Helper()
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1"+path, nil))
		if response.Code != status {
			t.Fatalf("GET %s: status %d with %s, want %d", path, response.Code, response.Body, status)
		}
		if target != nil {
			if err := json.Unmarshal(response.Body.Bytes(), target); err != nil {
				t.Fatalf("GET %s: %v", path, err)
			}
		}
	}

	var domains dto.Page[dto.LocalizedSummary]
	get("/domains?locale=km&limit=1", 200, &domains)
	if len(domains.Items) != 1 || !domains.HasMore || domains.Items[0].ResolvedLocale != "en" {
		t.Fatalf("unexpected localized domains page: %+v", domains)
	}
	var path dto.PathDetail
	get("/learning-paths/path-b", 200, &path)
	if len(path.Courses) != 1 || path.Courses[0].Slug != "shared-sql" || path.DomainID == path.Courses[0].DomainID {
		t.Fatalf("unexpected cross-domain path detail: %+v", path)
	}

	var courses dto.Page[dto.Course]
	get("/courses?pathId="+path.ID+"&level=beginner", 200, &courses)
	if len(courses.Items) != 1 || courses.Items[0].ID != path.Courses[0].ID {
		t.Fatalf("unexpected path-filtered courses: %+v", courses)
	}

	var course dto.CourseDetail
	get("/courses/former-sql?locale=ar", 200, &course)
	if course.Slug != "shared-sql" || len(course.Modules) != 1 || len(course.Modules[0].Lessons) != 1 ||
		course.Modules[0].Lessons[0].ResolvedLocale != "ar" || course.Modules[0].Lessons[0].ContentVersion != 2 {
		t.Fatalf("unexpected course detail: %+v", course)
	}

	const publicLesson = "/lessons/00000000-0000-0000-0000-000000000008?locale=ar"
	var lesson dto.Lesson
	get(publicLesson, 200, &lesson)
	if lesson.Body != "نص" || lesson.CourseID != course.ID ||
		len(lesson.Examples) != 1 || lesson.Examples[0].ResolvedLocale != "en" || lesson.QuizIDs == nil {
		t.Fatalf("unexpected lesson detail: %+v", lesson)
	}
	get("/lessons/00000000-0000-0000-0000-000000000009", 404, nil)
	get("/domains?limit=101", 400, nil)

	var examples dto.Page[dto.Example]
	get("/examples?type=prompt&category=sql", 200, &examples)
	if len(examples.Items) != 1 || examples.Items[0].Title != "Public example" {
		t.Fatalf("unexpected public examples: %+v", examples)
	}
	testLearnerState(t, ctx, orm)

	// Archiving the owning domain hides a shared course and its lessons through every public route.
	archiveDomain := orm.WithContext(ctx).Exec("UPDATE domains SET status = 'archived' WHERE slug = 'domain-a'")
	if err := archiveDomain.Error; err != nil {
		t.Fatal(err)
	}
	get(publicLesson, 404, nil)
	get("/courses/former-sql", 404, nil)
	get("/learning-paths/path-b", 200, &path)
	if len(path.Courses) != 0 {
		t.Fatalf("unexpected archived course on public path: %+v", path.Courses)
	}
	get("/courses?pathId="+path.ID, 200, &courses)
	if len(courses.Items) != 0 {
		t.Fatalf("unexpected archived path-filtered courses: %+v", courses.Items)
	}
	get("/examples?type=prompt", 200, &examples)
	if len(examples.Items) != 0 {
		t.Fatalf("unexpected archived examples: %+v", examples.Items)
	}
}
