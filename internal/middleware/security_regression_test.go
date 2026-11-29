package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Rajneesh180/finance-backend/internal/domain"
	"github.com/Rajneesh180/finance-backend/internal/service"
	"github.com/Rajneesh180/finance-backend/internal/testutil"
	"github.com/google/uuid"
)

func TestActiveAccountRevokesPrivileges(t *testing.T) {
	repo := testutil.NewMockUserRepo()
	auth := service.NewAuthService("test-secret", 15)
	user := &domain.User{ID:uuid.New(), Role:domain.RoleAdmin, IsActive:true}
	if err := repo.Create(context.Background(), user); err != nil { t.Fatal(err) }
	token, err := auth.GenerateToken(user)
	if err != nil { t.Fatal(err) }
	h := Auth(auth)(ActiveAccount(repo)(RequireRole(domain.RoleAdmin)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))))
	request := func() int {
		req := httptest.NewRequest(http.MethodGet, "/admin", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w.Code
	}
	if got := request(); got != 200 { t.Fatalf("active admin: %d", got) }
	user.Role = domain.RoleViewer
	if err := repo.Update(context.Background(), user); err != nil { t.Fatal(err) }
	if got := request(); got != 403 { t.Fatalf("demoted admin: %d", got) }
	user.IsActive = false
	if err := repo.Update(context.Background(), user); err != nil { t.Fatal(err) }
	if got := request(); got != 401 { t.Fatalf("disabled account: %d", got) }
}

func TestRateLimiterIgnoresForwardedHeader(t *testing.T) {
	rl := NewRateLimiter(0, 1)
	h := rl.Limit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for i, tc := range []struct{peer, forwarded string; status int}{
		{"192.0.2.1:1234", "198.51.100.1", 200},
		{"192.0.2.1:1235", "198.51.100.2", 429},
		{"192.0.2.2:1234", "198.51.100.1", 200},
	} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = tc.peer
		req.Header.Set("X-Forwarded-For", tc.forwarded)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tc.status { t.Fatalf("request %d: got %d want %d", i, w.Code, tc.status) }
	}
}
