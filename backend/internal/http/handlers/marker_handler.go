package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"backend/internal/auth"
	"backend/internal/service"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

type MarkerHandler struct {
	markerService *service.MarkerService
}

func NewMarkerHandler(markerService *service.MarkerService) *MarkerHandler {
	return &MarkerHandler{markerService: markerService}
}

// GET /api/markers
func (h *MarkerHandler) List(w http.ResponseWriter, r *http.Request) {
	markers, err := h.markerService.GetAll()
	if err != nil {
		http.Error(w, "no se pudieron obtener los markers", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(markers)
}

// GET /api/users/{id}/markers
func (h *MarkerHandler) ListByUser(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "id")
	userIDUint64, err := strconv.ParseUint(userIDStr, 10, 64)
	if err != nil {
		http.Error(w, "userID inválido", http.StatusBadRequest)
		return
	}
	userID := uint(userIDUint64)

	markers, err := h.markerService.GetByUserID(userID)
	if err != nil {
		http.Error(w, "no se pudieron obtener los markers", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(markers)
}

// ==== Crear marker ==== //

type createMarkerRequest struct {
	PlaceID *uint   `json:"place_id"`
	Lat     float64 `json:"lat"`
	Lng     float64 `json:"lng"`
	Note    string  `json:"note"`
}

// POST /api/markers  (requiere JWT)
func (h *MarkerHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createMarkerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "cuerpo de solicitud inválido", http.StatusBadRequest)
		return
	}

	// Validaciones simples
	if req.Lat == 0 && req.Lng == 0 {
		http.Error(w, "lat y lng son obligatorios", http.StatusBadRequest)
		return
	}

	// Leer token del header Authorization: Bearer <token>
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "falta encabezado Authorization", http.StatusUnauthorized)
		return
	}

	const prefix = "Bearer "
	if !strings.HasPrefix(authHeader, prefix) {
		http.Error(w, "formato de Authorization inválido", http.StatusUnauthorized)
		return
	}

	tokenString := strings.TrimSpace(authHeader[len(prefix):])

	// Validar el token y obtener userID
	userID, err := auth.ParseToken(tokenString)
	if err != nil {
		http.Error(w, "token inválido", http.StatusUnauthorized)
		return
	}

	input := service.CreateMarkerInput{
		PlaceID: req.PlaceID,
		Lat:     req.Lat,
		Lng:     req.Lng,
		Note:    req.Note,
	}

	marker, err := h.markerService.Create(userID, input)
	if err != nil {
		http.Error(w, "no se pudo crear el marker", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(marker)
}

// ==== Eliminar marker ==== //

// DELETE /api/markers/{id}  (requiere JWT, solo dueño)
func (h *MarkerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// ID del marker en la URL
	idStr := chi.URLParam(r, "id")
	idUint64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}
	id := uint(idUint64)

	// Leer token del header Authorization: Bearer <token>
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "falta encabezado Authorization", http.StatusUnauthorized)
		return
	}

	const prefix = "Bearer "
	if !strings.HasPrefix(authHeader, prefix) {
		http.Error(w, "formato de Authorization inválido", http.StatusUnauthorized)
		return
	}

	tokenString := strings.TrimSpace(authHeader[len(prefix):])

	// Validar el token y obtener userID
	userID, err := auth.ParseToken(tokenString)
	if err != nil {
		http.Error(w, "token inválido", http.StatusUnauthorized)
		return
	}

	// Intentar borrar (solo funcionará si el marker es suyo)
	if err := h.markerService.Delete(userID, id); err != nil {
		if err == gorm.ErrRecordNotFound {
			http.Error(w, "marker no encontrado o no te pertenece", http.StatusNotFound)
			return
		}
		http.Error(w, "error al eliminar marker", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
