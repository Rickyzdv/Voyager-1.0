package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"backend/internal/auth"
	"backend/internal/models"
	"backend/internal/service"

	sortpkg "sort"

	"github.com/go-chi/chi/v5"
)

type TripHandler struct {
	tripService *service.TripService
}

func NewTripHandler(tripService *service.TripService) *TripHandler {
	return &TripHandler{tripService: tripService}
}

// sortTrips aplica ordenamiento en memoria según el parámetro sort.
func sortTrips(trips []models.Trip, sortParam string) {
	switch sortParam {
	case "recent":
		// created_at DESC
		sortpkg.Slice(trips, func(i, j int) bool {
			return trips[i].CreatedAt.After(trips[j].CreatedAt)
		})
	case "popular":
		// favorites_count DESC
		sortpkg.Slice(trips, func(i, j int) bool {
			return trips[i].FavoritesCount > trips[j].FavoritesCount
		})
	}
}

// GET /api/trips
func (h *TripHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	sort := query.Get("sort")

	var userID *uint
	userIDStr := query.Get("user_id")
	if userIDStr != "" {
		parsed, err := strconv.ParseUint(userIDStr, 10, 64)
		if err != nil {
			http.Error(w, "user_id inválido", http.StatusBadRequest)
			return
		}
		u := uint(parsed)
		userID = &u
	}

	tag := query.Get("tag")

	opts := service.TripListOptions{
		Sort:   sort,
		UserID: userID,
		Tag:    tag,
	}

	trips, err := h.tripService.List(opts)
	if err != nil {
		http.Error(w, "error obteniendo trips", http.StatusInternalServerError)
		return
	}

	sortTrips(trips, sort)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trips)
}

// GET /api/trips/{id}
func (h *TripHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	idUint64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}
	id := uint(idUint64)

	trip, err := h.tripService.GetByID(id)
	if err != nil {
		switch err {
		case service.ErrTripNotFound:
			http.Error(w, "trip no encontrado", http.StatusNotFound)
		default:
			http.Error(w, "error obteniendo trip", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trip)
}

// GET /api/users/{id}/trips
func (h *TripHandler) ListByUser(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "id")
	userIDUint64, err := strconv.ParseUint(userIDStr, 10, 64)
	if err != nil {
		http.Error(w, "userID inválido", http.StatusBadRequest)
		return
	}
	userID := uint(userIDUint64)

	trips, err := h.tripService.GetByUserID(userID)
	if err != nil {
		http.Error(w, "error obteniendo trips del usuario", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trips)
}

// ===========================================
// Requests
// ===========================================

type createTripRequest struct {
	PlaceID uint `json:"place_id"`

	Title       string     `json:"title"`
	Description string     `json:"description"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`

	Tags           string  `json:"tags"`
	BudgetLevel    string  `json:"budget_level"`
	CoverImagePath *string `json:"cover_image_path"`
}

type updateTripRequest struct {
	PlaceID     *uint      `json:"place_id"`
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	Tags        *string    `json:"tags"`
	BudgetLevel *string    `json:"budget_level"`
}

// ===========================================
// Create
// ===========================================

// POST /api/trips  (requiere JWT)
func (h *TripHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createTripRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "cuerpo de solicitud inválido", http.StatusBadRequest)
		return
	}

	if req.Title == "" || req.PlaceID == 0 {
		http.Error(w, "title y place_id son obligatorios", http.StatusBadRequest)
		return
	}

	// Leer Authorization: Bearer <token>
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

	userID, err := auth.ParseToken(tokenString)
	if err != nil {
		http.Error(w, "token inválido", http.StatusUnauthorized)
		return
	}

	input := service.CreateTripInput{
		PlaceID:     req.PlaceID,
		Title:       req.Title,
		Description: req.Description,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,

		Tags:        strings.TrimSpace(req.Tags),
		BudgetLevel: strings.TrimSpace(req.BudgetLevel),
	}

	// cover_image_path opcional
	if req.CoverImagePath != nil {
		trimmed := strings.TrimSpace(*req.CoverImagePath)
		if trimmed != "" {
			input.CoverImagePath = &trimmed
		}
	}

	trip, err := h.tripService.Create(userID, input)
	if err != nil {
		http.Error(w, "no se pudo crear el trip", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(trip)
}

// ===========================================
// Update
// ===========================================

// PUT /api/trips/{id}  (requiere JWT, solo dueño)
func (h *TripHandler) Update(w http.ResponseWriter, r *http.Request) {
	// ID del trip en la URL
	idStr := chi.URLParam(r, "id")
	idUint64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}
	id := uint(idUint64)

	// Leer Authorization: Bearer <token>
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

	userID, err := auth.ParseToken(tokenString)
	if err != nil {
		http.Error(w, "token inválido", http.StatusUnauthorized)
		return
	}

	// Leer el body
	var req updateTripRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "cuerpo de solicitud inválido", http.StatusBadRequest)
		return
	}

	// Validación: al menos un campo para actualizar
	if req.PlaceID == nil &&
		req.Title == nil &&
		req.Description == nil &&
		req.StartDate == nil &&
		req.EndDate == nil &&
		req.Tags == nil &&
		req.BudgetLevel == nil {
		http.Error(w, "no se proporcionó ningún campo para actualizar", http.StatusBadRequest)
		return
	}

	input := service.UpdateTripInput{
		PlaceID:     req.PlaceID,
		Title:       req.Title,
		Description: req.Description,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
	}

	// Normalizar strings opcionales
	if req.Tags != nil {
		t := strings.TrimSpace(*req.Tags)
		input.Tags = &t
	}
	if req.BudgetLevel != nil {
		b := strings.TrimSpace(*req.BudgetLevel)
		input.BudgetLevel = &b
	}

	trip, err := h.tripService.Update(userID, id, input)
	if err != nil {
		if err == service.ErrTripNotFound {
			http.Error(w, "trip no encontrado o no te pertenece", http.StatusNotFound)
			return
		}
		http.Error(w, "no se pudo actualizar el trip", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trip)
}

// ===========================================
// Delete
// ===========================================

// DELETE /api/trips/{id}  (requiere JWT, solo dueño)
func (h *TripHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	idUint64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}
	id := uint(idUint64)

	// Leer Authorization: Bearer <token>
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

	userID, err := auth.ParseToken(tokenString)
	if err != nil {
		http.Error(w, "token inválido", http.StatusUnauthorized)
		return
	}

	if err := h.tripService.Delete(userID, id); err != nil {
		if err == service.ErrTripNotFound {
			http.Error(w, "trip no encontrado o no te pertenece", http.StatusNotFound)
			return
		}
		http.Error(w, "error eliminando trip", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ===========================================
// Upload image
// ===========================================

// POST /api/trips/{id}/image  (requiere JWT, solo dueño)
func (h *TripHandler) UploadImage(w http.ResponseWriter, r *http.Request) {
	// ID del trip en la URL
	idStr := chi.URLParam(r, "id")
	idUint64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}
	tripID := uint(idUint64)

	// Leer Authorization: Bearer <token>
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

	userID, err := auth.ParseToken(tokenString)
	if err != nil {
		http.Error(w, "token inválido", http.StatusUnauthorized)
		return
	}

	// Leer archivo del form-data: campo "image"
	file, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "no se pudo leer el archivo 'image'", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Validar extensión
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		http.Error(w, "solo se permiten imágenes .jpg, .jpeg o .png", http.StatusBadRequest)
		return
	}

	// Asegurar que exista ./uploads
	if err := os.MkdirAll("./uploads", 0755); err != nil {
		http.Error(w, "no se pudo crear directorio de uploads", http.StatusInternalServerError)
		return
	}

	// Nombre único
	newFileName := fmt.Sprintf("trip_%d_%d%s", tripID, time.Now().UnixNano(), ext)
	diskPath := filepath.Join("./uploads", newFileName)
	publicPath := "/uploads/" + newFileName

	// Crear archivo destino
	out, err := os.Create(diskPath)
	if err != nil {
		http.Error(w, "no se pudo guardar el archivo", http.StatusInternalServerError)
		return
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		http.Error(w, "error al escribir el archivo", http.StatusInternalServerError)
		return
	}

	// Actualizar trip en la BD
	trip, err := h.tripService.UpdateCoverImage(userID, tripID, publicPath)
	if err != nil {
		if err == service.ErrTripNotFound {
			http.Error(w, "trip no encontrado o no te pertenece", http.StatusNotFound)
			return
		}
		http.Error(w, "no se pudo actualizar la imagen del trip", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trip)
}
