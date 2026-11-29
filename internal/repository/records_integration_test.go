package repository_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Rajneesh180/finance-backend/internal/database"
	"github.com/Rajneesh180/finance-backend/internal/domain"
	"github.com/Rajneesh180/finance-backend/internal/repository"
	"github.com/Rajneesh180/finance-backend/internal/service"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

func TestFinancialRecordsPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := database.RunMigrations(ctx, pool); err != nil {
		t.Fatal(err)
	}
	users := repository.NewUserRepository(pool)
	records := repository.NewRecordRepository(pool)
	dash := repository.NewDashboardRepository(pool)
	svc := service.NewRecordService(records, dash)
	newUser := func() uuid.UUID {
		t.Helper()
		u := &domain.User{Email: uuid.NewString()+"@example.test", Password:"!test-only", Name:"Fixture", Role:domain.RoleAnalyst}
		if err := users.Create(ctx, u); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			c, stop := context.WithTimeout(context.Background(), 5*time.Second)
			defer stop()
			// Pool is closed by defer; use a separate connection for cleanup.
			p, err := pgxpool.New(c, dsn)
			if err != nil { t.Error(err); return }
			defer p.Close()
			if _, err := p.Exec(c, "DELETE FROM financial_records WHERE user_id=$1", u.ID); err != nil { t.Error(err) }
			if _, err := p.Exec(c, "DELETE FROM users WHERE id=$1", u.ID); err != nil { t.Error(err) }
		})
		return u.ID
	}
	owner, other := newUser(), newUser()
	create := func(id uuid.UUID, amount, kind string) *domain.FinancialRecord {
		t.Helper()
		r, err := svc.Create(ctx, id, domain.CreateRecordRequest{
			Amount:amount, Type:kind, Category:"fixture", Date:"2026-01-01",
		})
		if err != nil { t.Fatal(err) }
		return r
	}
	first := create(owner, "0.10", "income")
	create(owner, "0.20", "income")
	expense := create(owner, "0.01", "expense")
	create(other, "999.99", "income")
	got, err := svc.GetByID(ctx, first.ID, owner, false)
	if err != nil || !got.Amount.Equal(decimal.RequireFromString("0.10")) {
		t.Fatalf("decimal round trip: %v %v", got, err)
	}
	if _, err := svc.GetByID(ctx, first.ID, other, false); err != service.ErrNotOwner {
		t.Fatalf("owner check: %v", err)
	}
	page := domain.RecordFilter{Page:1, PerPage:2, SortBy:"date"}
	a, n, err := records.List(ctx, &owner, page)
	if err != nil || n != 3 || len(a) != 2 { t.Fatalf("first page: %d %v", n, err) }
	page.Page = 2
	b, n, err := records.List(ctx, &owner, page)
	if err != nil || n != 3 || len(b) != 1 || b[0].ID == a[0].ID || b[0].ID == a[1].ID { t.Fatalf("second page: %d %v", n, err) }
	summary, err := svc.Dashboard(ctx, &owner, "", "")
	if err != nil { t.Fatal(err) }
	if summary.RecordCount != 3 || !summary.NetBalance.Equal(decimal.RequireFromString("0.29")) || len(summary.Trend) != 1 {
		t.Fatalf("unexpected aggregate: %+v", summary)
	}
	if err := svc.Delete(ctx, expense.ID, owner, false); err != nil { t.Fatal(err) }
	summary, err = svc.Dashboard(ctx, &owner, "", "")
	if err != nil { t.Fatal(err) }
	if summary.RecordCount != 2 || !summary.NetBalance.Equal(decimal.RequireFromString("0.30")) {
		t.Fatalf("soft delete aggregate: %+v", summary)
	}
}
