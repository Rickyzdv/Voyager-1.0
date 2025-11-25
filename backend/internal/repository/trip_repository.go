package repository

import (
	"backend/internal/db"
	"backend/internal/models"

	"gorm.io/gorm"
)

type TripRepository struct {
	db *gorm.DB
}

func NewTripRepository() *TripRepository {
	return &TripRepository{
		db: db.GetDB(),
	}
}

// addFavoritesCount llena el campo FavoritesCount usando la tabla favorites.
func (r *TripRepository) addFavoritesCount(trips []models.Trip) error {
	if len(trips) == 0 {
		return nil
	}

	// Obtener IDs de trips
	ids := make([]uint, 0, len(trips))
	for _, t := range trips {
		ids = append(ids, t.ID)
	}

	// Resultado temporal para el COUNT(*)
	type favCountRow struct {
		TripID uint  `gorm:"column:trip_id"`
		Count  int64 `gorm:"column:count"`
	}

	var rows []favCountRow

	// Contar favoritos por trip_id
	if err := r.db.
		Table("favorites").
		Select("trip_id, COUNT(*) as count").
		Where("trip_id IN ?", ids).
		Group("trip_id").
		Scan(&rows).Error; err != nil {
		return err
	}

	// Pasar a mapa para lookup rápido
	counts := make(map[uint]int64)
	for _, row := range rows {
		counts[row.TripID] = row.Count
	}

	// Asignar al campo FavoritesCount de cada trip
	for i := range trips {
		trips[i].FavoritesCount = int(counts[trips[i].ID])
	}

	return nil
}

func (r *TripRepository) GetAll() ([]models.Trip, error) {
	var trips []models.Trip

	if err := r.db.
		Preload("User").
		Preload("Place").
		Find(&trips).Error; err != nil {
		return nil, err
	}

	// Agregar conteo de favoritos
	if err := r.addFavoritesCount(trips); err != nil {
		return nil, err
	}

	return trips, nil
}

// List ahora recibe parámetros simples, no el tipo del service
func (r *TripRepository) List(sort string, userID *uint, tag string) ([]models.Trip, error) {
	var trips []models.Trip

	query := r.db.Preload("User").Preload("Place")

	// Filtro por user_id (si viene)
	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}

	// Filtro por tag simple: busca substring en la columna tags
	if tag != "" {
		// Para Postgres, ILIKE hace búsqueda case-insensitive
		query = query.Where("tags ILIKE ?", "%"+tag+"%")
	}

	// Orden "recent" (NO hacemos aquí sort=popular)
	if sort == "recent" {
		query = query.Order("created_at DESC")
	}

	if err := query.Find(&trips).Error; err != nil {
		return nil, err
	}

	// Agregar conteo de favoritos
	if err := r.addFavoritesCount(trips); err != nil {
		return nil, err
	}

	return trips, nil
}

func (r *TripRepository) GetByID(id uint) (*models.Trip, error) {
	var trip models.Trip

	if err := r.db.
		Preload("User").
		Preload("Place").
		First(&trip, id).Error; err != nil {
		return nil, err
	}

	// Conteo de favoritos para un solo trip
	if err := r.addFavoritesCount([]models.Trip{trip}); err != nil {
		return nil, err
	}

	return &trip, nil
}

func (r *TripRepository) GetByUserID(userID uint) ([]models.Trip, error) {
	var trips []models.Trip

	if err := r.db.
		Preload("User").
		Preload("Place").
		Where("user_id = ?", userID).
		Find(&trips).Error; err != nil {
		return nil, err
	}

	// Conteo de favoritos
	if err := r.addFavoritesCount(trips); err != nil {
		return nil, err
	}

	return trips, nil
}

func (r *TripRepository) Create(trip *models.Trip) error {
	if err := r.db.Create(trip).Error; err != nil {
		return err
	}

	// Recargar con el usuario y el place
	if err := r.db.
		Preload("User").
		Preload("Place").
		First(trip, trip.ID).Error; err != nil {
		return err
	}

	// Conteo de favoritos (recién creado normalmente será 0)
	if err := r.addFavoritesCount([]models.Trip{*trip}); err != nil {
		return err
	}

	return nil
}

func (r *TripRepository) Update(trip *models.Trip) error {
	if err := r.db.Save(trip).Error; err != nil {
		return err
	}

	// Recargar con el usuario y el place
	if err := r.db.
		Preload("User").
		Preload("Place").
		First(trip, trip.ID).Error; err != nil {
		return err
	}

	// Conteo de favoritos
	if err := r.addFavoritesCount([]models.Trip{*trip}); err != nil {
		return err
	}

	return nil
}

func (r *TripRepository) DeleteByIDAndUser(id, userID uint) error {
	result := r.db.
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&models.Trip{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
