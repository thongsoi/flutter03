package main

import (
	"log"
	"net/http"
	"os"

	"github.com/thongsoi/flutter03/database"
	"github.com/thongsoi/flutter03/handlers"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	// Initialize database
	if err := database.InitDB(); err != nil {
		log.Fatal("Database connection failed:", err)
	}

	// Create table if not exists
	if err := database.CreateTable(); err != nil {
		log.Fatal("Table creation failed:", err)
	}

	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// CORS configuration
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"}, // For development only
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Routes
	r.Route("/api/items", func(r chi.Router) {
		r.Get("/", handlers.GetItems)
		r.Post("/", handlers.CreateItem)
		r.Delete("/{id}", handlers.DeleteItem)
	})

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
