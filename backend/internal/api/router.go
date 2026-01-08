package api

import (
	"net/http"

	"sandbox-runner/internal/docker"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rs/cors"
)

// NewRouter creates a new HTTP router with all routes configured
func NewRouter(dockerClient *docker.Client) http.Handler {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)

	// Create handlers
	fileHandler := NewFileHandler(dockerClient)
	containerHandler := NewContainerHandler(dockerClient)
	chatHandler := NewChatHandler(dockerClient)

	// API routes
	r.Route("/api", func(r chi.Router) {
		// File operations
		r.Get("/files", fileHandler.ListFiles)
		r.Get("/files/content", fileHandler.ReadFile)
		r.Post("/files/content", fileHandler.WriteFile)
		r.Post("/files/grep", fileHandler.GrepFiles)

		// Container operations
		r.Post("/container/start", containerHandler.Start)
		r.Post("/container/stop", containerHandler.Stop)
		r.Get("/container/status", containerHandler.Status)
		r.Delete("/container", containerHandler.Remove)

		// Chat (WebSocket)
		r.Get("/chat", chatHandler.HandleWebSocket)
	})

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Wrap with CORS
	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://localhost:3000", "http://127.0.0.1:5173"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	})

	return corsHandler.Handler(r)
}
