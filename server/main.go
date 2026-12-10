package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"drissmap/server/internal/database"
	"drissmap/server/internal/handlers"
)

func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	defer db.Close()

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "3000"
	}

	propertyHandler := &handlers.PropertyHandler{DB: db}
	authHandler := &handlers.AuthHandler{DB: db}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			respond(w, http.StatusServiceUnavailable, map[string]any{
				"success":  false,
				"database": "disconnected",
			})
			return
		}

		respond(w, http.StatusOK, map[string]any{
			"success":   true,
			"service":   "DrissMap API",
			"version":   "1.0.0",
			"database":  "connected",
			"timestamp": time.Now().UTC(),
		})
	})

	mux.HandleFunc("GET /api/properties", propertyHandler.List)
	mux.HandleFunc("GET /api/properties/{id}", propertyHandler.Get)

	mux.HandleFunc("POST /api/auth/register", authHandler.Register)

	mux.HandleFunc("POST /api/auth/login", authHandler.Login)
	mux.Handle("GET /api/auth/me",
		authHandler.RequireAuth(http.HandlerFunc(authHandler.Me)))
	mux.Handle("POST /api/auth/logout",
		authHandler.RequireAuth(http.HandlerFunc(authHandler.Logout)))

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("DrissMap API listening on port %s", port)
	log.Println("MariaDB connection established")

	log.Fatal(server.ListenAndServe())
}
