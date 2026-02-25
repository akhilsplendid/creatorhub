package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/akhilsplendid/creatorhub/content-service/internal/models"
	"github.com/akhilsplendid/creatorhub/content-service/internal/services"
	"github.com/gocql/gocql"
	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

// ContentHandler handles HTTP requests for content operations
type ContentHandler struct {
	service *services.ContentService
	logger  *zap.Logger
}

// NewContentHandler creates a new content handler
func NewContentHandler(service *services.ContentService, logger *zap.Logger) *ContentHandler {
	return &ContentHandler{
		service: service,
		logger:  logger,
	}
}

// CreateContent handles POST /api/v1/content
func (h *ContentHandler) CreateContent(w http.ResponseWriter, r *http.Request) {
	var req models.CreateContentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Get user ID from context (set by auth middleware)
	userID, ok := getUserIDFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Create content
	content, err := h.service.CreateContent(r.Context(), userID, &req)
	if err != nil {
		h.logger.Error("Failed to create content", zap.Error(err))
		respondError(w, http.StatusInternalServerError, "Failed to create content")
		return
	}

	respondJSON(w, http.StatusCreated, content)
}

// GetContent handles GET /api/v1/content/{id}
func (h *ContentHandler) GetContent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	contentIDStr := vars["id"]

	contentID, err := gocql.ParseUUID(contentIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid content ID")
		return
	}

	userID, ok := getUserIDFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	content, err := h.service.GetContent(r.Context(), userID, contentID)
	if err != nil {
		h.logger.Error("Failed to get content", zap.Error(err))
		respondError(w, http.StatusNotFound, "Content not found")
		return
	}

	respondJSON(w, http.StatusOK, content)
}

// ListContent handles GET /api/v1/content
func (h *ContentHandler) ListContent(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Parse query parameters
	filter := &models.ContentFilter{
		UserID: userID,
		Limit:  20, // default limit
	}

	// Parse platform filter
	if platform := r.URL.Query().Get("platform"); platform != "" {
		p := models.Platform(platform)
		filter.Platform = &p
	}

	// Parse status filter
	if status := r.URL.Query().Get("status"); status != "" {
		s := models.ContentStatus(status)
		filter.Status = &s
	}

	// Parse page state for pagination
	if pageState := r.URL.Query().Get("page_state"); pageState != "" {
		filter.PageState = []byte(pageState)
	}

	list, err := h.service.ListContent(r.Context(), filter)
	if err != nil {
		h.logger.Error("Failed to list content", zap.Error(err))
		respondError(w, http.StatusInternalServerError, "Failed to list content")
		return
	}

	respondJSON(w, http.StatusOK, list)
}

// UpdateContent handles PUT /api/v1/content/{id}
func (h *ContentHandler) UpdateContent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	contentIDStr := vars["id"]

	contentID, err := gocql.ParseUUID(contentIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid content ID")
		return
	}

	userID, ok := getUserIDFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req models.UpdateContentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.service.UpdateContent(r.Context(), userID, contentID, &req); err != nil {
		h.logger.Error("Failed to update content", zap.Error(err))
		respondError(w, http.StatusInternalServerError, "Failed to update content")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Content updated successfully",
	})
}

// DeleteContent handles DELETE /api/v1/content/{id}
func (h *ContentHandler) DeleteContent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	contentIDStr := vars["id"]

	contentID, err := gocql.ParseUUID(contentIDStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid content ID")
		return
	}

	userID, ok := getUserIDFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	if err := h.service.DeleteContent(r.Context(), userID, contentID); err != nil {
		h.logger.Error("Failed to delete content", zap.Error(err))
		respondError(w, http.StatusInternalServerError, "Failed to delete content")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Content deleted successfully",
	})
}

// Helper functions

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]interface{}{
		"error": message,
	})
}

func getUserIDFromContext(ctx interface{}) (gocql.UUID, bool) {
	// This would be set by auth middleware
	// For now, return a dummy UUID
	// In production, extract from JWT claims in context
	userID, _ := gocql.ParseUUID("00000000-0000-0000-0000-000000000001")
	return userID, true
}
