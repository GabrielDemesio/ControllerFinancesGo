package http

import (
	"context"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"example.com/finance/internal/infra/auth"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
)

type ctxKey string

const userIDKey ctxKey = "userID"

func WithCommon(next http.Handler) http.Handler {
	return middleware.RequestID(middleware.RealIP(middleware.Recoverer(next)))
}

func RateLimit(next http.Handler) http.Handler {
	rateStr := os.Getenv("RATE_LIMIT")
	rate := 60
	if n, err := strconv.Atoi(rateStr); err == nil {
		rate = n
	}
	return httprate.LimitByIP(rate, time.Minute)(next)
}

func AuthMiddleware(jwt *auth.JWT) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if !strings.HasPrefix(h, "Bearer ") {
				http.Error(w, "missing token", http.StatusUnauthorized)
				return
			}
			tok := strings.TrimPrefix(h, "Bearer ")
			claims, err := jwt.Parse(tok)
			if err != nil {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}
			uidF, ok := claims["sub"]
			if !ok {
				http.Error(w, "invalid claims", http.StatusUnauthorized)
				return
			}
			var uid int64
			switch v := uidF.(type) {
			case float64:
				uid = int64(v)
			case int64:
				uid = v
			default:
				http.Error(w, "invalid uid", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userIDKey, uid)))
		})
	}
}

func UserIDFromCtx(ctx context.Context) int64 {
	if v := ctx.Value(userIDKey); v != nil {
		if id, ok := v.(int64); ok {
			return id
		}
	}
	return 0
}
