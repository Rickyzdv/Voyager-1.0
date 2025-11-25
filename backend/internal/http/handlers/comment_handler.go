package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"backend/internal/auth"
	"backend/internal/service"

	"github.com/go-chi/chi/v5"
)

type CommentHandler struct {
	commentService *service.CommentService
}

func NewCommentHandler(commentService *service.CommentService) *CommentHandler {
	return &CommentHandler{commentService: commentService}
}

// body esperado: { "content": "texto del comentario" }
type createCommentRequest struct {
	Content string `json:"content"`
}

// GET /api/experiences/{id}/comments
func (h *CommentHandler) ListByExperience(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	idUint64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}
	experienceID := uint(idUint64)

	comments, err := h.commentService.ListByExperience(experienceID)
	if err != nil {
		http.Error(w, "error obteniendo comentarios", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comments)
}

// POST /api/experiences/{id}/comments  (requiere JWT)
func (h *CommentHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	idUint64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}
	experienceID := uint(idUint64)

	// ✅ Igual que en FavoriteHandler: obtener userID desde JWT
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		http.Error(w, "usuario no autenticado", http.StatusUnauthorized)
		return
	}

	var req createCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	comment, err := h.commentService.CreateComment(r.Context(), userID, experienceID, req.Content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(comment); err != nil {
		http.Error(w, "error escribiendo respuesta", http.StatusInternalServerError)
		return
	}
}
