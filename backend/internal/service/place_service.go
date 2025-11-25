package service

import (
	"backend/internal/models"
	"backend/internal/repository"
)

type PlaceService struct {
	repo *repository.PlaceRepository
}

func NewPlaceService(repo *repository.PlaceRepository) *PlaceService {
	return &PlaceService{repo: repo}
}

func (s *PlaceService) GetAll() ([]models.Place, error) {
	return s.repo.GetAll()
}

func (s *PlaceService) GetByID(id uint) (*models.Place, error) {
	return s.repo.GetByID(id)
}

// UpdateImage actualiza solo la imagen de un Place
func (s *PlaceService) UpdateImage(id uint, imagePath string) (*models.Place, error) {
	place, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	place.ImagePath = imagePath

	if err := s.repo.Update(place); err != nil {
		return nil, err
	}

	return place, nil
}
