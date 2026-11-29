package main

import (
	"fmt"
	"context"
	"strings"
	"net/http"
	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const userIDKey contextKey = "userID"

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      fmt.Println("Request received:", r.Method, r.URL.Path)

      next.ServeHTTP(w, r)		
	})
}

func postOnlyMiddleware(next http.Handler ) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Request received:", r.Method, r.URL.Path)

		if r.Method != http.MethodPost {
				http.Error(w, "POST only", http.StatusMethodNotAllowed)
				return			
		}

		next.ServeHTTP(w, r)
	})
}

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth_header := r.Header.Get("Authorization")
		if auth_header == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		if !strings.HasPrefix(auth_header, "Bearer ") {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
		}

		tokenString := strings.TrimPrefix(auth_header, "Bearer ")
    
		if tokenString == "" {
      http.Error(w, "Unauthorized", http.StatusUnauthorized)
      return
    }

		parsedToken, err := jwt.ParseWithClaims(
			tokenString,
			&TokenClaims{},
			func(token *jwt.Token) (any, error) {
				if token.Method != jwt.SigningMethodHS256 {
					return nil, fmt.Errorf("unexpected signing method")
				}
				return jwtSecret, nil
			},
		)

		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		claims, ok := parsedToken.Claims.(*TokenClaims)
		if !ok {
			http.Error(w, "Failed to parse claims", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, claims.UserID)
		newRequest := r.WithContext(ctx)


		next.ServeHTTP(w, newRequest)

	})
}