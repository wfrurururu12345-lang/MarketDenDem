package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"marketplace/internal/auth"
)

type contextKey string

const userIDKey contextKey = "authenticated_user_id"

func RequireAuth(
	tokens *auth.TokenManager,
	next http.Handler,
) http.Handler {

	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		parts := strings.Fields(
			r.Header.Get("Authorization"),
		)

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") {

			unauthorized(w)
			return
		}

		userID, err := tokens.Validate(parts[1])
		if err != nil {
			unauthorized(w)
			return
		}

		ctx := context.WithValue(
			r.Context(),
			userIDKey,
			userID,
		)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func UserID(ctx context.Context) string {
	id, _ := ctx.Value(userIDKey).(string)
	return id
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": map[string]string{
			"code":    "UNAUTHORIZED",
			"message": "Требуется авторизация",
		},
	})
}
