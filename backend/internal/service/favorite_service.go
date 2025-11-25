package service

import (
	"backend/internal/models"
	"backend/internal/repository"
	"errors"

	"gorm.io/gorm"
)

type FavoriteService struct {
	repo *repository.FavoriteRepository
}

func NewFavoriteService(repo *repository.FavoriteRepository) *FavoriteService {
	return &FavoriteService{repo: repo}
}

func (s *FavoriteService) ListByUser(userID uint) ([]models.Favorite, error) {
	return s.repo.ListByUser(userID)
}

func (s *FavoriteService) Create(userID uint, placeID, experienceID, tripID *uint) (*models.Favorite, error) {
	// Debe venir exactamente UNO de los tres IDs
	count := 0
	if placeID != nil {
		count++
	}
	if experienceID != nil {
		count++
	}
	if tripID != nil {
		count++
	}
	if count != 1 {
		return nil, ErrInvalidFavoriteTarget
	}

	// 1) Ver si ya existe un favorito igual
	existing, err := s.repo.FindByUserAndTarget(userID, placeID, experienceID, tripID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		// Ya existía → devolvemos el mismo favorito (no duplicamos fila)
		return existing, nil
	}

	// 2) Crear uno nuevo
	return s.repo.Create(userID, placeID, experienceID, tripID)
}

var (
	ErrInvalidFavoriteTarget = errors.New("debes enviar exactamente uno de: place_id, experience_id o trip_id")
	ErrFavoriteNotFound      = errors.New("favorito no encontrado")
	ErrForbiddenFavorite     = errors.New("no tienes permiso para eliminar este favorito")
)

func (s *FavoriteService) Delete(userID, favoriteID uint) error {
	fav, err := s.repo.GetByID(favoriteID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrFavoriteNotFound
		}
		return err
	}

	// Solo el dueño puede borrar
	if fav.UserID != userID {
		return ErrForbiddenFavorite
	}

	return s.repo.Delete(favoriteID)
}

func (s *FavoriteService) GetMyFavorites(userID uint) ([]models.Favorite, error) {
	return s.repo.ListByCurrentUser(userID)
}
