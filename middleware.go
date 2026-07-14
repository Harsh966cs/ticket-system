package main

import (
	"context"
	"net/http"
	"strings"
)

// contextKey avoids collisions with other packages that might also
// store values in the request context.
type contextKey string

const userIDContextKey contextKey = "userID"

// authenticate wraps a handler and requires a valid
// "Authorization: Bearer <token>" header. On success it stores the
// caller's user_id in the request context so downstream handlers can
// do ownership checks without re-parsing the token.
func authenticate(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeError(w, http.StatusUnauthorized, "missing Authorization header")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			writeError(w, http.StatusUnauthorized, "Authorization header must be in the form: Bearer <token>")
			return
		}
		tokenString := strings.TrimSpace(parts[1])

		userID, err := verifyToken(tokenString)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		ctx := context.WithValue(r.Context(), userIDContextKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// userIDFromContext pulls the authenticated user's id out of the request
// context. It's only meaningful on routes wrapped with authenticate().
func userIDFromContext(r *http.Request) (uint, bool) {
	id, ok := r.Context().Value(userIDContextKey).(uint)
	return id, ok
}
