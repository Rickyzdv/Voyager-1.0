package repository

import (
	"context"

	"backend/internal/db"
	"backend/internal/models"

	"gorm.io/gorm"
)

type CommentRepository struct {
	db *gorm.DB
}

func NewCommentRepository() *CommentRepository {
	return &CommentRepository{
		db: db.GetDB(),
	}
}

// Lista comentarios de una experiencia concreta
func (r *CommentRepository) ListByExperience(experienceID uint) ([]models.Comment, error) {
	var comments []models.Comment

	if err := r.db.
		Preload("User").
		Where("experience_id = ?", experienceID).
		Order("created_at ASC").
		Find(&comments).Error; err != nil {
		return nil, err
	}

	return comments, nil
}

// Crea un nuevo comentario
func (r *CommentRepository) Create(ctx context.Context, c *models.Comment) error {
	// Primero crea el comentario
	if err := r.db.WithContext(ctx).Create(c).Error; err != nil {
		return err
	}

	// Luego recarga el comentario con el User asociado
	return r.db.WithContext(ctx).
		Preload("User").
		First(c, c.ID).Error
}
