package api

import (
	"encoding/json"
	"net/http"

	"sandbox-runner/internal/docker"
)

// FileHandler handles file-related API requests
type FileHandler struct {
	dockerClient *docker.Client
}

// NewFileHandler creates a new FileHandler
func NewFileHandler(dockerClient *docker.Client) *FileHandler {
	return &FileHandler{dockerClient: dockerClient}
}

// ListFiles handles GET /api/files
func (h *FileHandler) ListFiles(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	if path == "" {
		path = docker.AppDir
	}

	files, err := h.dockerClient.ListFiles(r.Context(), path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(files)
}

// ReadFile handles GET /api/files/content
func (h *FileHandler) ReadFile(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	if path == "" {
		http.Error(w, "path parameter required", http.StatusBadRequest)
		return
	}

	content, err := h.dockerClient.ReadFile(r.Context(), path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"content": content,
		"path":    path,
	})
}

// WriteFileRequest represents a request to write a file
type WriteFileRequest struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// WriteFile handles POST /api/files/content
func (h *FileHandler) WriteFile(w http.ResponseWriter, r *http.Request) {
	var req WriteFileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Path == "" {
		http.Error(w, "path is required", http.StatusBadRequest)
		return
	}

	if err := h.dockerClient.WriteFile(r.Context(), req.Path, req.Content); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"path":   req.Path,
	})
}

// GrepRequest represents a grep search request
type GrepRequest struct {
	Pattern string `json:"pattern"`
	Path    string `json:"path"`
}

// GrepFiles handles POST /api/files/grep
func (h *FileHandler) GrepFiles(w http.ResponseWriter, r *http.Request) {
	var req GrepRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Pattern == "" {
		http.Error(w, "pattern is required", http.StatusBadRequest)
		return
	}

	results, err := h.dockerClient.GrepFiles(r.Context(), req.Pattern, req.Path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"results": results,
		"pattern": req.Pattern,
	})
}
