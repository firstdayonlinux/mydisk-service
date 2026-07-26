package middleware

import (
	"errors"
	myjwt "mydisk-service/internal/lib/jwt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if header == "" {
			http.Error(w, "header must be not nil", http.StatusUnauthorized)
			return
		}
		header = strings.TrimPrefix(header, "Bearer ")

		claims, err := myjwt.VerifyToken(header)
		if err != nil {
			if errors.Is(err, jwt.ErrTokenExpired) {
				http.Error(w, "token expired", http.StatusUnauthorized)
				return
			}
			if errors.Is(err, jwt.ErrSignatureInvalid) {
				http.Error(w, "invalid signature", http.StatusUnauthorized)
				return
			}
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		ctx := r.Context()
		ctx = contextWithUserID(ctx, claims.ID)
		ctx = contextWithUserEmail(ctx, claims.Email)

		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	})
}
