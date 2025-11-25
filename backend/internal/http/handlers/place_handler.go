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

	"backend/internal/service"

	"github.com/go-chi/chi/v5"
)

type PlaceHandler struct {
	placeService *service.PlaceService
}

func NewPlaceHandler(placeService *service.PlaceService) *PlaceHandler {
	return &PlaceHandler{placeService: placeService}
}

// GET /api/places
func (h *PlaceHandler) List(w http.ResponseWriter, r *http.Request) {
	places, err := h.placeService.GetAll()
	if err != nil {
		http.Error(w, "no se pudieron obtener los lugares", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(places)
}

// GET /api/places/{id}
func (h *PlaceHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	idUint64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}
	id := uint(idUint64)

	place, err := h.placeService.GetByID(id)
	if err != nil {
		http.Error(w, "lugar no encontrado", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(place)
}

// POST /api/places/{id}/image  (requiere JWT, se configura en router)
// Campo de formulario: "image"
func (h *PlaceHandler) UploadImage(w http.ResponseWriter, r *http.Request) {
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

	filename := "place_" + strconv.FormatUint(idUint64, 10) + "_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ext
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

	place, err := h.placeService.UpdateImage(id, publicPath)
	if err != nil {
		http.Error(w, "no se pudo actualizar la imagen del lugar", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(place)
}
