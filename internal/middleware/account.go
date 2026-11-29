package middleware

import (
	"net/http"

	"github.com/Rajneesh180/finance-backend/internal/api"
	"github.com/Rajneesh180/finance-backend/internal/repository"
)

// ActiveAccount must follow Auth. It rejects disabled/deleted accounts and
// uses the current database role instead of the role captured at token issuance.
func ActiveAccount(users repository.UserRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetClaims(r.Context())
			if claims == nil {
				api.Unauthorized(w, "authentication required")
				return
			}
			user, err := users.GetByID(r.Context(), claims.UserID)
			if err != nil {
				api.Error(w, http.StatusServiceUnavailable, "account_unavailable", "unable to verify account")
				return
			}
			if user == nil || !user.IsActive || user.DeletedAt != nil || !user.Role.IsValid() {
				api.Unauthorized(w, "account unavailable")
				return
			}
			claims.Role = user.Role
			claims.Email = user.Email
			next.ServeHTTP(w, r)
		})
	}
}
