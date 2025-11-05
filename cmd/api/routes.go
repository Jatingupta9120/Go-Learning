package main

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// User is a simple struct for demo
type User struct {
	ID   int    `json:"id"`   //we are telling here for json take id in json not ID
	Name string `json:"name"` //we are telling here for json take name in json not Name
}

func main() {
	// 1. Create a new router
	r := chi.NewRouter()

	// 2. Add middleware
	r.Use(middleware.Logger)    // Logs requests
	r.Use(middleware.Recoverer) // Recovers from panics

	// 3. Root route
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to the Chi server!"))
	})

	// 4. JSON route
	r.Get("/user", func(w http.ResponseWriter, r *http.Request) {
		user := User{ID: 1, Name: "Alice"}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(user)
	})

	// 5. Route with path parameter
	r.Get("/user/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id") // get ID from URL
		response := map[string]string{"message": "You requested user " + id}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	// 6. Route with query parameter
	r.Get("/search", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query().Get("q")
		response := map[string]string{"search": query}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	// 7. Start server
	http.ListenAndServe(":3000", r)
}
