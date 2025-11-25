package service

import (
	"backend/internal/models"
	"backend/internal/repository"
	"time"

	"gorm.io/gorm"
)

type ExperienceService struct {
	repo *repository.ExperienceRepository
}

func NewExperienceService(repo *repository.ExperienceRepository) *ExperienceService {
	return &ExperienceService{repo: repo}
}

func (s *ExperienceService) GetAll() ([]models.Experience, error) {
	return s.repo.GetAll()
}

func (s *ExperienceService) GetByID(id uint) (*models.Experience, error) {
	return s.repo.GetByID(id)
}

func (s *ExperienceService) GetByPlaceID(placeID uint) ([]models.Experience, error) {
	// 👈 SOLO pasa placeID al repo, sin sort ni nada extra
	return s.repo.GetByPlaceID(placeID)
}

func (s *ExperienceService) GetByUserID(userID uint) ([]models.Experience, error) {
	return s.repo.GetByUserID(userID)
}

// Input para crear una nueva experiencia
type CreateExperienceInput struct {
	PlaceID   uint
	Title     string
	Content   string
	Rating    *int
	VisitDate *time.Time
	ImagePath string // 👈 NUEVO
	Tags      string // 👈 NUEVO
}

// Input para actualizar una experiencia
type UpdateExperienceInput struct {
	Title     *string
	Content   *string
	Rating    *int
	VisitDate *time.Time
}

func (s *ExperienceService) Create(userID uint, input CreateExperienceInput) (*models.Experience, error) {
	experience := &models.Experience{
		UserID:  userID,
		PlaceID: input.PlaceID,
		Title:   input.Title,
		Content: input.Content,
	}

	if input.Rating != nil {
		experience.Rating = *input.Rating
	}

	if input.VisitDate != nil {
		experience.VisitDate = *input.VisitDate
	}

	// 👇 NUEVO: usar la ruta de imagen enviada por el front
	if input.ImagePath != "" {
		experience.ImagePath = input.ImagePath
	}

	// 👇 NUEVO: usar tags si vienen
	if input.Tags != "" {
		experience.Tags = input.Tags
	}

	if err := s.repo.Create(experience); err != nil {
		return nil, err
	}

	return experience, nil
}

// Delete elimina una experiencia si pertenece al usuario
func (s *ExperienceService) Delete(userID, id uint) error {
	return s.repo.DeleteByIDAndUser(id, userID)
}

// Update actualiza una experiencia si pertenece al usuario
func (s *ExperienceService) Update(userID, id uint, input UpdateExperienceInput) (*models.Experience, error) {
	// 1. Obtener la experiencia
	experience, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// 2. Verificar que sea del usuario
	if experience.UserID != userID {
		// Mismo comportamiento que si no existiera: 404 en el handler
		return nil, gorm.ErrRecordNotFound
	}

	// 3. Actualizar solo los campos que llegaron
	if input.Title != nil {
		experience.Title = *input.Title
	}
	if input.Content != nil {
		experience.Content = *input.Content
	}
	if input.Rating != nil {
		experience.Rating = *input.Rating
	}
	if input.VisitDate != nil {
		experience.VisitDate = *input.VisitDate
	}

	// 4. Guardar cambios
	if err := s.repo.Update(experience); err != nil {
		return nil, err
	}

	return experience, nil
}

// UpdateImage actualiza solo la imagen de una experiencia (si es del usuario)
func (s *ExperienceService) UpdateImage(userID, id uint, imagePath string) (*models.Experience, error) {
	experience, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if experience.UserID != userID {
		return nil, gorm.ErrRecordNotFound
	}

	experience.ImagePath = imagePath

	if err := s.repo.Update(experience); err != nil {
		return nil, err
	}

	return experience, nil
}

func (s *ExperienceService) Save(experience *models.Experience) error {
	return s.repo.Update(experience)
}
