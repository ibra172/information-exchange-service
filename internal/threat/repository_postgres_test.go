package threat

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/ibra172/information-exchange-service/internal/apperr"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresIntegration(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	admin, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	schema := fmt.Sprintf("threat_test_%d", time.Now().UnixNano())
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := admin.Exec(cleanupCtx, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Errorf("cleanup schema: %v", err)
		}
	}()
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	migration, err := os.ReadFile("../../migrations/000001_create_threats.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(migration)); err != nil {
		t.Fatal(err)
	}
	service := NewService(NewPostgresRepository(pool, 3*time.Second))
	runContract(t, NewHandler(service).Routes())
	// При конкурентном создании уникальность обеспечивает ограничение БД.
	// Разный регистр одного MD5 не должен позволять сохранить две записи.
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, md5 := range []string{"cccccccccccccccccccccccccccccccc", "CCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCC"} {
		wg.Add(1)
		go func(md5 string) {
			defer wg.Done()
			_, err := service.CreateThreat(ctx, md5, "concurrent", "")
			results <- err
		}(md5)
	}
	wg.Wait()
	close(results)
	successes, conflicts := 0, 0
	for err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, apperr.ErrConflict):
			conflicts++
		default:
			t.Fatalf("unexpected concurrent create error: %v", err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("successes=%d conflicts=%d", successes, conflicts)
	}
	// Намеренно вызываем настоящую SQL-ошибку во временной схеме теста.
	// Клиент должен получить общий ответ 500 без подробностей PostgreSQL.
	if _, err := pool.Exec(ctx, "DROP TABLE threats"); err != nil {
		t.Fatal(err)
	}
	rec := request(t, NewHandler(service).Routes(), "GET", "/info/d41d8cd98f00b204e9800998ecf8427e", "", 500)
	if rec.Body.String() != "{\"message\":\"Failed to get threat\"}\n" {
		t.Fatalf("internal details leaked: %s", rec.Body.String())
	}
}
