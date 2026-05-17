package mw

import (
	"context"
	"net/http"
	"strings"

	"max-chatbot/internal/model"
	"max-chatbot/internal/service"
)

type contextKey string

const UserContextKey contextKey = "user"

func MaxAuthMiddleware(authService service.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Missing Authorization header", http.StatusUnauthorized)
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || parts[0] != "WebAppData" {
				http.Error(w, "Invalid Authorization format", http.StatusUnauthorized)
				return
			}

			initData := parts[1]

			user, err := authService.AuthenticateUser(r.Context(), initData)
			if err != nil {
				http.Error(w, "Unauthorized: "+err.Error(), http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), UserContextKey, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserFromContext(ctx context.Context) *model.User {
	user, ok := ctx.Value(UserContextKey).(*model.User)
	if !ok {
		return nil
	}
	return user
}
