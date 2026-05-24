package middleware

import (
	"encoding/json"
	"net/http"
	"runtime/debug"
)

// ErrorHandler provides centralized error handling by recovering from panics
// and returning a standardized JSON response.
func ErrorHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				// We could log the error and stack trace here if a logger was passed.
				// For now, we simply prevent the server from crashing and return a JSON error.
				_ = debug.Stack()
				
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				
				response := map[string]interface{}{
					"error":   "Internal Server Error",
					"message": "An unexpected error occurred",
				}
				
				json.NewEncoder(w).Encode(response)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
