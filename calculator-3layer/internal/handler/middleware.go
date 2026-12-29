package handler

import (
	"context"
	"net/http"
	"strings"

	"calculator-api/internal/service"
)

type contextKey string

const userKey contextKey = "user"

// Authenticate: "aap kaun ho?" (fail = 401)
func (h *Handler) Authenticate(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			sendError(w, http.StatusUnauthorized, "token zaroori hai")
			return
		}
		claims, err := h.auth.VerifyToken(token)
		if err != nil {
			sendError(w, http.StatusUnauthorized, "token ghalat ya expire ho gaya hai")
			return
		}
		ctx := context.WithValue(r.Context(), userKey, claims)
		next(w, r.WithContext(ctx))
	}
}

// RequireRole: "aap ko ijazat hai?" (fail = 403)
func RequireRole(role string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if currentUser(r).Role != role {
			sendError(w, http.StatusForbidden, "aap ko ijazat nahi")
			return
		}
		next(w, r)
	}
}

func currentUser(r *http.Request) service.Claims {
	claims, _ := r.Context().Value(userKey).(service.Claims)
	return claims
}
