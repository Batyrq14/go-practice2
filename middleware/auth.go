package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Before handler
		fmt.Printf("-> middleware BEFORE: %s %s\n", r.Method, r.URL.Path)

		// Check API key
		apiKey := r.Header.Get("X-API-Key")
		if apiKey != "secret123" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})

			// After handler (blocked)
			fmt.Println("<- middleware AFTER: unauthorized")
			return
		}

		// Call next handler
		next.ServeHTTP(w, r)

		// After handler
		fmt.Printf("<- middleware AFTER: %s %s\n", r.Method, r.URL.Path)
	})
}
