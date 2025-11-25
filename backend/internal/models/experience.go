package models

import "time"

type Experience struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null" json:"user_id"`
	PlaceID   uint      `gorm:"not null" json:"place_id"`
	Title     string    `gorm:"size:150;not null" json:"title"`
	Content   string    `gorm:"type:text" json:"content"`
	Rating    int       `json:"rating"`
	VisitDate time.Time `json:"visit_date"`
	ImagePath string    `gorm:"type:text" json:"image_path"`
	Tags      string    `gorm:"type:text" json:"tags"`

	// 🔥 NUEVO: conteo de favoritos (no columna real)
	FavoritesCount int `gorm:"-" json:"favorites_count"`

	User  User  `gorm:"foreignKey:UserID;references:ID" json:"user"`
	Place Place `gorm:"foreignKey:PlaceID;references:ID" json:"place"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
