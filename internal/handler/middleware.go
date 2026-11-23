package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"marketplace/internal/pkg/jwtutil"
	"marketplace/internal/pkg/response"
)

type contextKey string

const ctxUserID contextKey = "user_id"
const ctxUserEmail contextKey = "user_email"

func AuthMiddleware(jwtMgr *jwtutil.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
				response.Unauthorized(w, "missing or invalid authorization header")
				return
			}
			token := strings.TrimPrefix(auth, "Bearer ")
			claims, err := jwtMgr.ValidateAccess(token)
			if err != nil {
				response.Unauthorized(w, "invalid or expired token")
				return
			}
			ctx := context.WithValue(r.Context(), ctxUserID, claims.UserID)
			ctx = context.WithValue(ctx, ctxUserEmail, claims.Email)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func OptionalAuthMiddleware(jwtMgr *jwtutil.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			if auth != "" && strings.HasPrefix(auth, "Bearer ") {
				token := strings.TrimPrefix(auth, "Bearer ")
				if claims, err := jwtMgr.ValidateAccess(token); err == nil {
					ctx := context.WithValue(r.Context(), ctxUserID, claims.UserID)
					ctx = context.WithValue(ctx, ctxUserEmail, claims.Email)
					r = r.WithContext(ctx)
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func getUserID(r *http.Request) (uuid.UUID, bool) {
	id, ok := r.Context().Value(ctxUserID).(uuid.UUID)
	return id, ok
}