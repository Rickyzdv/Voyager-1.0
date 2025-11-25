package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"backend/internal/auth"
	"backend/internal/service"

	"github.com/go-chi/chi/v5"
)

type FavoriteHandler struct {
	favoriteService *service.FavoriteService
}

func NewFavoriteHandler(favoriteService *service.FavoriteService) *FavoriteHandler {
	return &FavoriteHandler{favoriteService: favoriteService}
}

// ===== Tipos de request/response =====

type createFavoriteRequest struct {
	PlaceID      *uint `json:"place_id"`
	ExperienceID *uint `json:"experience_id"`
	TripID       *uint `json:"trip_id"` // Nuevo
}

// ===== Handlers =====

// GET /api/users/{id}/favorites
func (h *FavoriteHandler) ListByUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	idUint64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}
	userID := uint(idUint64)

	favorites, err := h.favoriteService.ListByUser(userID)
	if err != nil {
		http.Error(w, "error obteniendo favoritos", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(favorites)
}

// POST /api/favorites  (requiere JWT)
func (h *FavoriteHandler) Create(w http.ResponseWriter, r *http.Request) {
	// Obtener userID desde el contexto (JWT)
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		http.Error(w, "usuario no autenticado", http.StatusUnauthorized)
		return
	}

	var req createFavoriteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	fav, err := h.favoriteService.Create(userID, req.PlaceID, req.ExperienceID, req.TripID)
	if err != nil {
		switch err {
		case service.ErrInvalidFavoriteTarget:
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		default:
			http.Error(w, "error creando favorito", http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(fav)
}

// DELETE /api/favorites/{id}  (requiere JWT)
func (h *FavoriteHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// userID desde el contexto (JWT)
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		http.Error(w, "usuario no autenticado", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	idUint64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}
	favID := uint(idUint64)

	err = h.favoriteService.Delete(userID, favID)
	if err != nil {
		switch err {
		case service.ErrFavoriteNotFound:
			http.Error(w, "favorito no encontrado", http.StatusNotFound)
		case service.ErrForbiddenFavorite:
			http.Error(w, "no autorizado para eliminar este favorito", http.StatusForbidden)
		default:
			http.Error(w, "error eliminando favorito", http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent) // 204 sin body
}

// GET /api/favorites  (requiere JWT)
func (h *FavoriteHandler) GetMine(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		http.Error(w, "usuario no autenticado", http.StatusUnauthorized)
		return
	}

	favorites, err := h.favoriteService.GetMyFavorites(userID)
	if err != nil {
		http.Error(w, "error obteniendo favoritos", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(favorites)
}
