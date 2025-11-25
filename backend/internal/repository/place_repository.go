package repository

import (
	"backend/internal/db"
	"backend/internal/models"

	"gorm.io/gorm"
)

type PlaceRepository struct {
	db *gorm.DB
}

func NewPlaceRepository() *PlaceRepository {
	return &PlaceRepository{
		db: db.GetDB(),
	}
}

// GetAll devuelve todos los lugares
func (r *PlaceRepository) GetAll() ([]models.Place, error) {
	var places []models.Place
	if err := r.db.Find(&places).Error; err != nil {
		return nil, err
	}
	return places, nil
}

// GetByID busca un lugar por su ID
func (r *PlaceRepository) GetByID(id uint) (*models.Place, error) {
	var place models.Place
	if err := r.db.First(&place, id).Error; err != nil {
		return nil, err
	}
	return &place, nil
}

// Update guarda cambios en un lugar existente
func (r *PlaceRepository) Update(place *models.Place) error {
	return r.db.Save(place).Error
}
