package api

import (
	"encoding/json"
	"net/http"

	"sandbox-runner/internal/docker"
)

// ContainerHandler handles container-related API requests
type ContainerHandler struct {
	dockerClient *docker.Client
}

// NewContainerHandler creates a new ContainerHandler
func NewContainerHandler(dockerClient *docker.Client) *ContainerHandler {
	return &ContainerHandler{dockerClient: dockerClient}
}

// Start handles POST /api/container/start
func (h *ContainerHandler) Start(w http.ResponseWriter, r *http.Request) {
	if err := h.dockerClient.StartContainer(r.Context()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "starting",
		"message": "Container is starting. Next.js will be initialized shortly.",
	})
}

// Stop handles POST /api/container/stop
func (h *ContainerHandler) Stop(w http.ResponseWriter, r *http.Request) {
	if err := h.dockerClient.StopContainer(r.Context()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "stopped",
	})
}

// Status handles GET /api/container/status
func (h *ContainerHandler) Status(w http.ResponseWriter, r *http.Request) {
	status, err := h.dockerClient.GetStatus(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

// Remove handles DELETE /api/container
func (h *ContainerHandler) Remove(w http.ResponseWriter, r *http.Request) {
	if err := h.dockerClient.RemoveContainer(r.Context()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "removed",
	})
}
