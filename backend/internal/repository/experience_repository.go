package repository

import (
	"backend/internal/db"
	"backend/internal/models"

	"gorm.io/gorm"
)

type ExperienceRepository struct {
	db *gorm.DB
}

func NewExperienceRepository() *ExperienceRepository {
	return &ExperienceRepository{
		db: db.GetDB(),
	}
}

// addFavoritesCount llena FavoritesCount para experiencias usando la tabla favorites.
func (r *ExperienceRepository) addFavoritesCount(experiences []models.Experience) error {
	if len(experiences) == 0 {
		return nil
	}

	ids := make([]uint, 0, len(experiences))
	for _, e := range experiences {
		ids = append(ids, e.ID)
	}

	type favCountRow struct {
		ExperienceID uint  `gorm:"column:experience_id"`
		Count        int64 `gorm:"column:count"`
	}

	var rows []favCountRow

	if err := r.db.
		Table("favorites").
		Select("experience_id, COUNT(*) as count").
		Where("experience_id IN ?", ids).
		Group("experience_id").
		Scan(&rows).Error; err != nil {
		return err
	}

	counts := make(map[uint]int64)
	for _, row := range rows {
		counts[row.ExperienceID] = row.Count
	}

	for i := range experiences {
		experiences[i].FavoritesCount = int(counts[experiences[i].ID])
	}

	return nil
}

// GetAll devuelve todas las experiencias con sus relaciones (User y Place)
func (r *ExperienceRepository) GetAll() ([]models.Experience, error) {
	var experiences []models.Experience
	if err := r.db.
		Preload("User").
		Preload("Place").
		Find(&experiences).Error; err != nil {
		return nil, err
	}

	// 🔥 Conteo de favoritos
	if err := r.addFavoritesCount(experiences); err != nil {
		return nil, err
	}

	return experiences, nil
}

// List devuelve experiencias y permite ordenarlas según el parámetro sort.
func (r *ExperienceRepository) List(sort string) ([]models.Experience, error) {
	var experiences []models.Experience

	query := r.db.
		Preload("User").
		Preload("Place")

	// ?sort=recent -> ordenar por created_at DESC
	if sort == "recent" {
		query = query.Order("created_at DESC")
	}

	if err := query.Find(&experiences).Error; err != nil {
		return nil, err
	}

	return experiences, nil
}

// GetByID devuelve una experiencia por ID (con User y Place)
func (r *ExperienceRepository) GetByID(id uint) (*models.Experience, error) {
	var experience models.Experience
	if err := r.db.
		Preload("User").
		Preload("Place").
		First(&experience, id).Error; err != nil {
		return nil, err
	}

	if err := r.addFavoritesCount([]models.Experience{experience}); err != nil {
		return nil, err
	}

	return &experience, nil
}

// GetByPlaceID devuelve todas las experiencias de un lugar específico
func (r *ExperienceRepository) GetByPlaceID(placeID uint) ([]models.Experience, error) {
	var experiences []models.Experience
	if err := r.db.
		Preload("User").
		Preload("Place").
		Where("place_id = ?", placeID).
		Find(&experiences).Error; err != nil {
		return nil, err
	}

	if err := r.addFavoritesCount(experiences); err != nil {
		return nil, err
	}

	return experiences, nil
}

// GetByUserID devuelve todas las experiencias de un usuario específico
func (r *ExperienceRepository) GetByUserID(userID uint) ([]models.Experience, error) {
	var experiences []models.Experience
	if err := r.db.
		Preload("User").
		Preload("Place").
		Where("user_id = ?", userID).
		Find(&experiences).Error; err != nil {
		return nil, err
	}

	if err := r.addFavoritesCount(experiences); err != nil {
		return nil, err
	}

	return experiences, nil
}

// Create guarda una nueva experiencia en la base de datos
func (r *ExperienceRepository) Create(experience *models.Experience) error {
	if err := r.db.Create(experience).Error; err != nil {
		return err
	}

	// Recargar la experiencia con relaciones
	if err := r.db.
		Preload("User").
		Preload("Place").
		First(experience, experience.ID).Error; err != nil {
		return err
	}

	// 🔥 Conteo de favoritos
	if err := r.addFavoritesCount([]models.Experience{*experience}); err != nil {
		return err
	}

	return nil
}

// Update actualiza una experiencia existente en la base de datos
func (r *ExperienceRepository) Update(experience *models.Experience) error {
	if err := r.db.Save(experience).Error; err != nil {
		return err
	}

	// Recargar la experiencia con relaciones
	if err := r.db.
		Preload("User").
		Preload("Place").
		First(experience, experience.ID).Error; err != nil {
		return err
	}

	// 🔥 Conteo de favoritos
	if err := r.addFavoritesCount([]models.Experience{*experience}); err != nil {
		return err
	}

	return nil
}

// DeleteByIDAndUser borra una experiencia solo si pertenece a ese usuario
func (r *ExperienceRepository) DeleteByIDAndUser(id, userID uint) error {
	result := r.db.
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&models.Experience{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
