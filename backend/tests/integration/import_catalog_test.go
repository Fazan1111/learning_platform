package integration

import (
	"context"
	"testing"

	"gorm.io/gorm"

	"aipath/backend/internal/catalog/dto"
	"aipath/backend/internal/catalog/importer"
	"aipath/backend/internal/catalog/repo"
)

func testSecondDomainImport(t *testing.T, ctx context.Context, db *gorm.DB) {
	t.Helper()

	manifest, err := importer.Load("testdata/second-domain")
	if err != nil {
		t.Fatal(err)
	}
	alias := map[string]any{
		"slug": "synthetic-shared-sql-path", "path_id": "00000000-0000-0000-0000-000000000003",
	}
	if err := db.Table("learning_path_slug_aliases").Create(&alias).Error; err != nil {
		t.Fatal(err)
	}
	if err := manifest.Apply(ctx, db); err == nil {
		t.Fatal("import succeeded despite an existing alias collision")
	}
	var count int64
	query := db.Table("domains").Where("slug = ?", "synthetic-data-engineering")
	if err := query.Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("failed import left %d domains, query error: %v", count, err)
	}
	if err := db.Exec("DELETE FROM learning_path_slug_aliases WHERE slug = ?", alias["slug"]).Error; err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := manifest.Apply(ctx, db); err != nil {
			t.Fatal(err)
		}
	}

	publicCatalogRepository := repo.NewPublicCatalogRepository(db)
	for _, slug := range []string{"synthetic-sql-path", "synthetic-shared-sql-path"} {
		path, err := publicCatalogRepository.Path(ctx, dto.Identifier{Value: slug}, "en")
		if err != nil || len(path.Courses) != 1 || path.Courses[0].Slug != "synthetic-sql" {
			t.Fatalf("path %s did not reuse the SQL course: %v, %v", slug, path.Courses, err)
		}
	}
	for _, locale := range []string{"en", "km", "ms", "ar"} {
		lessonID := "77813273-91e1-4a50-bf53-773fdf470007"
		lesson, err := publicCatalogRepository.Lesson(ctx, lessonID, locale)
		if err != nil || lesson.ResolvedLocale != locale || lesson.Body == "" {
			t.Fatalf("imported lesson %s is unavailable: %v", locale, err)
		}
	}
}
