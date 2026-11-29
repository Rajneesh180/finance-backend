package service

import (
	"testing"
	"time"

	"github.com/Rajneesh180/finance-backend/internal/domain"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestAmountPrecision(t *testing.T) {
	for _, tc := range []struct {
		input string
		valid bool
	}{
		{"1500.50", true},
		{"0.01", true},
		{"9999999999999.99", true},
		{"0.001", false},
		{"10000000000000.00", false},
		{"0.00", false},
		{"-1", false},
		{"1e3", false},
		{"1.234", false},
	} {
		t.Run(tc.input, func(t *testing.T) {
			_, err := parseAmount(tc.input)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%t, error=%v", tc.valid, err)
			}
		})
	}
}

func TestTokenSecurity(t *testing.T) {
	svc := NewAuthService("test-secret", 15)
	id := uuid.New()
	for _, tc := range []struct {
		name string
		method jwt.SigningMethod
		exp *jwt.NumericDate
		sub string
	}{
		{"wrong algorithm", jwt.SigningMethodHS512, jwt.NewNumericDate(time.Now().Add(time.Hour)), id.String()},
		{"missing expiry", jwt.SigningMethodHS256, nil, id.String()},
		{"expired", jwt.SigningMethodHS256, jwt.NewNumericDate(time.Now().Add(-time.Hour)), id.String()},
		{"wrong subject", jwt.SigningMethodHS256, jwt.NewNumericDate(time.Now().Add(time.Hour)), uuid.NewString()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claims := Claims{UserID:id, Role:domain.RoleAdmin, RegisteredClaims:jwt.RegisteredClaims{Subject:tc.sub, ExpiresAt:tc.exp}}
			token, err := jwt.NewWithClaims(tc.method, claims).SignedString([]byte("test-secret"))
			if err != nil { t.Fatal(err) }
			if _, err := svc.ValidateToken(token); err == nil { t.Fatal("invalid token accepted") }
		})
	}
}
