package repository

import (
	"backend/internal/db"
	"backend/internal/models"

	"gorm.io/gorm"
)

type MarkerRepository struct {
	db *gorm.DB
}

func NewMarkerRepository() *MarkerRepository {
	return &MarkerRepository{
		db: db.GetDB(),
	}
}

// GetAll devuelve todos los markers con sus relaciones (User y Place)
func (r *MarkerRepository) GetAll() ([]models.Marker, error) {
	var markers []models.Marker
	if err := r.db.
		Preload("User").
		Preload("Place").
		Find(&markers).Error; err != nil {
		return nil, err
	}
	return markers, nil
}

// GetByUserID devuelve todos los markers de un usuario específico
func (r *MarkerRepository) GetByUserID(userID uint) ([]models.Marker, error) {
	var markers []models.Marker
	if err := r.db.
		Preload("User").
		Preload("Place").
		Where("user_id = ?", userID).
		Find(&markers).Error; err != nil {
		return nil, err
	}
	return markers, nil
}

// Create guarda un nuevo marker en la base de datos
func (r *MarkerRepository) Create(marker *models.Marker) error {
	if err := r.db.Create(marker).Error; err != nil {
		return err
	}

	// Recargar el marker con relaciones
	if err := r.db.
		Preload("User").
		Preload("Place").
		First(marker, marker.ID).Error; err != nil {
		return err
	}

	return nil
}

// DeleteByIDAndUser borra un marker solo si pertenece a ese usuario
func (r *MarkerRepository) DeleteByIDAndUser(id, userID uint) error {
	result := r.db.
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&models.Marker{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
