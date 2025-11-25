// internal/repository/contact_message_repository.go
package repository

import (
	"backend/internal/db"
	"backend/internal/models"

	"gorm.io/gorm"
)

type ContactMessageRepository struct {
	db *gorm.DB
}

func NewContactMessageRepository() *ContactMessageRepository {
	return &ContactMessageRepository{
		db: db.GetDB(),
	}
}

func (r *ContactMessageRepository) Create(msg *models.ContactMessage) error {
	return r.db.Create(msg).Error
}
