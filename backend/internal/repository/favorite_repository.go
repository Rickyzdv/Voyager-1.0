package repository

import (
	"backend/internal/db"
	"backend/internal/models"
	"errors"

	"gorm.io/gorm"
)

type FavoriteRepository struct {
	db *gorm.DB
}

func NewFavoriteRepository() *FavoriteRepository {
	return &FavoriteRepository{
		db: db.GetDB(),
	}
}

// Lista los favoritos de un usuario (lugares, experiencias y trips)
func (r *FavoriteRepository) ListByUser(userID uint) ([]models.Favorite, error) {
	var favorites []models.Favorite

	if err := r.db.
		Preload("Place").
		Preload("Experience").
		Preload("Trip").
		Preload("User").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&favorites).Error; err != nil {
		return nil, err
	}

	return favorites, nil
}

// Crea un favorito para un usuario (place, experience o trip)
func (r *FavoriteRepository) Create(userID uint, placeID, experienceID, tripID *uint) (*models.Favorite, error) {
	fav := &models.Favorite{
		UserID:       userID,
		PlaceID:      placeID,
		ExperienceID: experienceID,
		TripID:       tripID,
	}

	if err := r.db.Create(fav).Error; err != nil {
		return nil, err
	}

	// Recargamos con Preload para devolverlo completo
	if err := r.db.
		Preload("Place").
		Preload("Experience").
		Preload("Trip").
		Preload("User").
		First(fav, fav.ID).Error; err != nil {
		return nil, err
	}

	return fav, nil
}

// Busca si ya existe un favorito para ese usuario y ese destino
// (place, experience o trip, exactamente uno)
func (r *FavoriteRepository) FindByUserAndTarget(userID uint, placeID, experienceID, tripID *uint) (*models.Favorite, error) {
	var fav models.Favorite

	query := r.db.Where("user_id = ?", userID)

	if placeID != nil {
		query = query.Where("place_id = ?", *placeID)
	}
	if experienceID != nil {
		query = query.Where("experience_id = ?", *experienceID)
	}
	if tripID != nil {
		query = query.Where("trip_id = ?", *tripID)
	}

	if err := query.
		Preload("Place").
		Preload("Experience").
		Preload("Trip").
		Preload("User").
		First(&fav).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			// No existe aún
			return nil, nil
		}

		return nil, err
	}

	return &fav, nil
}

// Obtiene un favorito por ID
func (r *FavoriteRepository) GetByID(id uint) (*models.Favorite, error) {
	var fav models.Favorite
	if err := r.db.First(&fav, id).Error; err != nil {
		return nil, err
	}
	return &fav, nil
}

// Elimina un favorito por ID
func (r *FavoriteRepository) Delete(id uint) error {
	return r.db.Delete(&models.Favorite{}, id).Error
}

// Lista favoritos del usuario autenticado (mismo que ListByUser, pero separado por claridad)
func (r *FavoriteRepository) ListByCurrentUser(userID uint) ([]models.Favorite, error) {
	var favorites []models.Favorite

	err := r.db.
		Preload("Place").
		Preload("Experience").
		Preload("Trip").
		Preload("User").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&favorites).Error

	if err != nil {
		return nil, err
	}

	return favorites, nil
}
