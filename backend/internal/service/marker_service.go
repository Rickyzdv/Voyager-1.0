package service

import (
	"backend/internal/models"
	"backend/internal/repository"
)

type MarkerService struct {
	repo *repository.MarkerRepository
}

func NewMarkerService(repo *repository.MarkerRepository) *MarkerService {
	return &MarkerService{repo: repo}
}

func (s *MarkerService) GetAll() ([]models.Marker, error) {
	return s.repo.GetAll()
}

func (s *MarkerService) GetByUserID(userID uint) ([]models.Marker, error) {
	return s.repo.GetByUserID(userID)
}

// Input para crear un nuevo marker
type CreateMarkerInput struct {
	PlaceID *uint
	Lat     float64
	Lng     float64
	Note    string
}

// Create crea un nuevo marker asociado a un usuario
func (s *MarkerService) Create(userID uint, input CreateMarkerInput) (*models.Marker, error) {
	marker := &models.Marker{
		UserID: userID,
		Lat:    input.Lat,
		Lng:    input.Lng,
		Note:   input.Note,
	}

	if input.PlaceID != nil {
		marker.PlaceID = input.PlaceID
	}

	if err := s.repo.Create(marker); err != nil {
		return nil, err
	}

	return marker, nil
}

// Delete elimina un marker si pertenece al usuario
func (s *MarkerService) Delete(userID, id uint) error {
	return s.repo.DeleteByIDAndUser(id, userID)
}
