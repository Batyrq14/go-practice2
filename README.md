### 1. **Middleware (`auth.go`)**
- Runs before the handler.
- Logs messages before and after handler execution.
- Validates `X-API-Key` header.

```go
func AuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        log.Println(">> Before AuthMiddleware")

        apiKey := r.Header.Get("X-API-Key")
        if apiKey != "secret123" {
            http.Error(w, "Forbidden", http.StatusForbidden)
            return
        }

        next.ServeHTTP(w, r)

        log.Println("<< After AuthMiddleware")
    })
}
```
### 2. **User Handler (handler.go)**
- Reads id query parameter.
- Returns it as JSON.

```go
func UserHandler(w http.ResponseWriter, r *http.Request) {
    id := r.URL.Query().Get("id")
    if id == "" {
        http.Error(w, "Missing id parameter", http.StatusBadRequest)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"user_id": id})
}
```

### 3. **Main Application (main.go)**
- Registers routes.
- Wraps the user handler with the middleware.
- Starts the HTTP server on port 8080.

```go
func main() {
    mux := http.NewServeMux()

    // Route with middleware
    mux.Handle("/user", middleware.AuthMiddleware(http.HandlerFunc(user.UserHandler)))

    log.Println("Server running on http://localhost:8080")
    http.ListenAndServe(":8080", mux)
}
```

### 4. **Main Application (main.go)**
- Registers routes.
- Wraps the user handler with the middleware.
- Starts the HTTP server on port 8080.
```go
func main() {
    mux := http.NewServeMux()

    // Route with middleware
    mux.Handle("/user", middleware.AuthMiddleware(http.HandlerFunc(user.UserHandler)))

    log.Println("Server running on http://localhost:8080")
    http.ListenAndServe(":8080", mux)
}
```
