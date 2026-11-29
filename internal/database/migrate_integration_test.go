package database

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestConcurrentMigrations(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" { t.Skip("TEST_DATABASE_URL not configured") }
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil { t.Fatal(err) }
	defer pool.Close()

	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); errs <- RunMigrations(ctx, pool) }()
	}
	wg.Wait()
	close(errs)
	for err := range errs { if err != nil { t.Fatal(err) } }
	var active int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM users WHERE id IN ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11','b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22','c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a33') AND is_active").Scan(&active); err != nil { t.Fatal(err) }
	if active != 0 { t.Fatalf("%d seeded accounts still active", active) }
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM schema_migrations WHERE version = '005_disable_demo_users'").Scan(&count); err != nil { t.Fatal(err) }
	if count != 1 { t.Fatalf("revocation migration count = %d", count) }
}
