package integration

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"aipath/backend/config"
	"aipath/backend/internal/catalog/model"
	"aipath/backend/migrations"
	"aipath/backend/pkg/db"
	"aipath/backend/shared/base"
)

func TestCatalogMigrationAllowsCrossDomainCourseReuse(t *testing.T) {
	databaseName := os.Getenv("DB_TEST_NAME")
	if databaseName == "" {
		t.Skip("DB_TEST_NAME must identify a disposable PostgreSQL database")
	}

	t.Setenv("DB_NAME", databaseName)
	settings, err := config.LoadMigrationDatabase()
	if err != nil {
		t.Fatal(err)
	}
	config, err := db.ConnectionConfig(settings)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	t.Run("isolated schema", func(t *testing.T) {
		schema := "test_catalog_" + hex.EncodeToString(suffix[:])
		admin := stdlib.OpenDB(*config)
		defer admin.Close()
		if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize()); err != nil {
			t.Fatal(err)
		}

		config.RuntimeParams["search_path"] = schema
		db := stdlib.OpenDB(*config)
		defer db.Close()

		if err := migrations.Apply(ctx, db); err != nil {
			t.Fatalf("initial migration: %v", err)
		}
		if _, err := db.ExecContext(ctx, "UPDATE catalog_generation SET generation = 5"); err != nil {
			t.Fatal(err)
		}
		if err := migrations.Apply(ctx, db); err != nil {
			t.Fatalf("repeat migration: %v", err)
		}

		var generation int
		if err := db.QueryRowContext(ctx, "SELECT generation FROM catalog_generation").Scan(&generation); err != nil {
			t.Fatal(err)
		}
		if generation != 5 {
			t.Fatalf("repeat migration changed the catalog generation to %d", generation)
		}

		if _, err := db.ExecContext(ctx, `
			INSERT INTO domains (id, slug, status, sort_order) VALUES
			  ('00000000-0000-0000-0000-000000000001', 'domain-a', 'draft', 0),
			  ('00000000-0000-0000-0000-000000000002', 'domain-b', 'draft', 1);
			INSERT INTO learning_paths (id, domain_id, slug, status, sort_order) VALUES
			  ('00000000-0000-0000-0000-000000000003',
			   '00000000-0000-0000-0000-000000000001', 'path-a', 'draft', 0),
			  ('00000000-0000-0000-0000-000000000004',
			   '00000000-0000-0000-0000-000000000002', 'path-b', 'draft', 0);
			INSERT INTO courses (id, domain_id, slug, status, level, sort_order) VALUES
			  ('00000000-0000-0000-0000-000000000005',
			   '00000000-0000-0000-0000-000000000001', 'shared-sql', 'draft', 'beginner', 0);
			INSERT INTO learning_path_courses (path_id, course_id, sort_order) VALUES
			  ('00000000-0000-0000-0000-000000000003', '00000000-0000-0000-0000-000000000005', 0),
			  ('00000000-0000-0000-0000-000000000004', '00000000-0000-0000-0000-000000000005', 0);
		`); err != nil {
			t.Fatal(err)
		}

		var domains, courses int
		if err := db.QueryRowContext(ctx, `
			SELECT COUNT(DISTINCT p.domain_id), COUNT(DISTINCT pc.course_id)
			FROM learning_path_courses pc JOIN learning_paths p ON p.id = pc.path_id
		`).Scan(&domains, &courses); err != nil {
			t.Fatal(err)
		}
		if domains != 2 || courses != 1 {
			t.Fatalf("got %d domains sharing %d courses, want 2 domains sharing 1 course", domains, courses)
		}

		orm, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{})
		if err != nil {
			t.Fatal(err)
		}
		repository := base.NewRepo[model.Domain](orm)
		domain := model.Domain{Slug: "crud-domain", Status: "draft", SortOrder: 2}
		if err := repository.Create(ctx, &domain); err != nil {
			t.Fatal(err)
		}
		if domain.ID == "" || domain.CreatedAt.IsZero() || domain.UpdatedAt.IsZero() {
			t.Fatal("create did not populate the base model fields")
		}
		original, err := repository.FindByID(ctx, domain.ID)
		if err != nil {
			t.Fatal(err)
		}
		if err := repository.UpdateByID(ctx, domain.ID, map[string]any{"sort_order": 0}); err != nil {
			t.Fatal(err)
		}

		found, err := repository.FindByID(ctx, domain.ID)
		if err != nil {
			t.Fatal(err)
		}
		if found.SortOrder != 0 || !found.CreatedAt.Equal(original.CreatedAt) {
			t.Fatal("update did not save zero-valued field or preserve creation time")
		}
		page, err := repository.List(ctx, 0, 3)
		if err != nil || len(page) != 3 {
			t.Fatalf("list got %d rows with error %v, want three rows", len(page), err)
		}
		all, err := repository.ListAll(ctx)
		if err != nil || len(all) != 3 {
			t.Fatalf("list all got %d rows with error %v, want three rows", len(all), err)
		}
		for i := 1; i < len(all); i++ {
			if all[i-1].ID >= all[i].ID {
				t.Fatalf("list all is not in stable ID order: %q before %q", all[i-1].ID, all[i].ID)
			}
		}
		if err := repository.DeleteByID(ctx, domain.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := repository.FindByID(ctx, domain.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("lookup after delete got %v, want record not found", err)
		}
		t.Run("public API", func(t *testing.T) { testPublishedCatalog(t, ctx, orm) })
		t.Run("second domain import", func(t *testing.T) { testSecondDomainImport(t, ctx, orm) })
	})
}
