package handlers

import (
	"encoding/json"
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
	"gorm.io/gorm"
)

type ExperienceHandler struct {
	experienceService *service.ExperienceService
}

// sortExperiences aplica ordenamiento en memoria según el parámetro sort.
func sortExperiences(exps []models.Experience, sortParam string) {
	switch sortParam {
	case "recent":
		// created_at DESC
		sortpkg.Slice(exps, func(i, j int) bool {
			return exps[i].CreatedAt.After(exps[j].CreatedAt)
		})
	case "popular":
		// favorites_count DESC
		sortpkg.Slice(exps, func(i, j int) bool {
			return exps[i].FavoritesCount > exps[j].FavoritesCount
		})
	}
}

func NewExperienceHandler(experienceService *service.ExperienceService) *ExperienceHandler {
	return &ExperienceHandler{experienceService: experienceService}
}

// GET /api/experiences
func (h *ExperienceHandler) List(w http.ResponseWriter, r *http.Request) {
	sortParam := r.URL.Query().Get("sort")

	experiences, err := h.experienceService.GetAll()
	if err != nil {
		http.Error(w, "no se pudieron obtener las experiencias", http.StatusInternalServerError)
		return
	}

	// 🔥 Ordenar según sort=recent o sort=popular
	sortExperiences(experiences, sortParam)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(experiences)
}

// GET /api/experiences/{id}
func (h *ExperienceHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	idUint64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}
	id := uint(idUint64)

	experience, err := h.experienceService.GetByID(id)
	if err != nil {
		http.Error(w, "experiencia no encontrada", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(experience)
}

// GET /api/places/{placeID}/experiences
func (h *ExperienceHandler) ListByPlace(w http.ResponseWriter, r *http.Request) {
	placeIDStr := chi.URLParam(r, "placeID")
	placeIDUint64, err := strconv.ParseUint(placeIDStr, 10, 64)
	if err != nil {
		http.Error(w, "placeID inválido", http.StatusBadRequest)
		return
	}
	placeID := uint(placeIDUint64)

	sortParam := r.URL.Query().Get("sort")

	experiences, err := h.experienceService.GetByPlaceID(placeID)
	if err != nil {
		http.Error(w, "no se pudieron obtener las experiencias", http.StatusInternalServerError)
		return
	}

	// 🔥 Ordenar según sort
	sortExperiences(experiences, sortParam)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(experiences)
}

// GET /api/users/{id}/experiences
func (h *ExperienceHandler) ListByUser(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "id")
	userIDUint64, err := strconv.ParseUint(userIDStr, 10, 64)
	if err != nil {
		http.Error(w, "userID inválido", http.StatusBadRequest)
		return
	}
	userID := uint(userIDUint64)

	experiences, err := h.experienceService.GetByUserID(userID)
	if err != nil {
		http.Error(w, "no se pudieron obtener las experiencias", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(experiences)
}

// ==== Crear experiencia ==== //

type createExperienceRequest struct {
	PlaceID   uint       `json:"place_id"`
	Title     string     `json:"title"`
	Content   string     `json:"content"`
	Rating    *int       `json:"rating"`
	VisitDate *time.Time `json:"visit_date"`
	ImagePath string     `json:"image_path"`
	Tags      string     `json:"tags"`
}

type updateExperienceRequest struct {
	Title     *string    `json:"title"`
	Content   *string    `json:"content"`
	Rating    *int       `json:"rating"`
	VisitDate *time.Time `json:"visit_date"`
}

// POST /api/experiences  (requiere JWT)
func (h *ExperienceHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createExperienceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "cuerpo de solicitud inválido", http.StatusBadRequest)
		return
	}

	// Validaciones simples
	if req.PlaceID == 0 || req.Title == "" {
		http.Error(w, "place_id y title son obligatorios", http.StatusBadRequest)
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
	input := service.CreateExperienceInput{
		PlaceID:   req.PlaceID,
		Title:     req.Title,
		Content:   req.Content,
		Rating:    req.Rating,
		VisitDate: req.VisitDate,
		ImagePath: req.ImagePath, // 👈
		Tags:      req.Tags,      // 👈
	}

	experience, err := h.experienceService.Create(userID, input)
	if err != nil {
		http.Error(w, "no se pudo crear la experiencia", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(experience)
}

// PUT /api/experiences/{id}  (requiere JWT, solo dueño)
func (h *ExperienceHandler) Update(w http.ResponseWriter, r *http.Request) {
	// ID de la experiencia en la URL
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

	// Leer el body
	var req updateExperienceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "cuerpo de solicitud inválido", http.StatusBadRequest)
		return
	}

	// Validación: al menos un campo
	if req.Title == nil && req.Content == nil && req.Rating == nil && req.VisitDate == nil {
		http.Error(w, "no se proporcionó ningún campo para actualizar", http.StatusBadRequest)
		return
	}

	input := service.UpdateExperienceInput{
		Title:     req.Title,
		Content:   req.Content,
		Rating:    req.Rating,
		VisitDate: req.VisitDate,
	}

	experience, err := h.experienceService.Update(userID, id, input)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			http.Error(w, "experiencia no encontrada o no te pertenece", http.StatusNotFound)
			return
		}
		http.Error(w, "no se pudo actualizar la experiencia", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(experience)
}

// ==== Eliminar experiencia ==== //

// DELETE /api/experiences/{id}  (requiere JWT, solo dueño)
func (h *ExperienceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// ID de la experiencia en la URL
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

	// Intentar borrar (solo funcionará si la experiencia es suya)
	if err := h.experienceService.Delete(userID, id); err != nil {
		http.Error(w, "experiencia no encontrada o no te pertenece", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// POST /api/experiences/{id}/image  (requiere JWT, solo dueño)
// Campo de formulario: "image"
func (h *ExperienceHandler) UploadImage(w http.ResponseWriter, r *http.Request) {
	// Limitar tamaño razonable del formulario (10 MB)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "cuerpo multipart inválido o demasiado grande", http.StatusBadRequest)
		return
	}

	idStr := chi.URLParam(r, "id")
	idUint64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}
	id := uint(idUint64)

	// Obtener userID desde el contexto (AuthMiddleware ya corrió)
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		http.Error(w, "usuario no autenticado", http.StatusUnauthorized)
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "no se pudo leer el archivo (campo 'image')", http.StatusBadRequest)
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		http.Error(w, "solo se permiten imágenes .jpg, .jpeg o .png", http.StatusBadRequest)
		return
	}

	uploadDir := "./uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		http.Error(w, "no se pudo crear el directorio de uploads", http.StatusInternalServerError)
		return
	}

	filename := "experience_" + strconv.FormatUint(idUint64, 10) + "_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ext
	fullPath := filepath.Join(uploadDir, filename)

	dst, err := os.Create(fullPath)
	if err != nil {
		http.Error(w, "no se pudo guardar el archivo", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, "error al escribir el archivo", http.StatusInternalServerError)
		return
	}

	publicPath := "/uploads/" + filename

	experience, err := h.experienceService.UpdateImage(userID, id, publicPath)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			http.Error(w, "experiencia no encontrada o no te pertenece", http.StatusNotFound)
			return
		}
		http.Error(w, "no se pudo actualizar la imagen de la experiencia", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(experience)
}
