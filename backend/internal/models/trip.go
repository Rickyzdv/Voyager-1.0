package models

import "time"

type Trip struct {
	ID     uint `gorm:"primaryKey" json:"id"`
	UserID uint `gorm:"not null"    json:"user_id"`

	// NUEVO: lugar principal al que se asocia este trip
	PlaceID uint `json:"place_id"`

	Title       string    `gorm:"size:150;not null" json:"title"`
	Description string    `gorm:"type:text"         json:"description"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`

	// Imagen de portada del itinerario
	CoverImagePath string `gorm:"type:text" json:"cover_image_path"`

	// Tags para filtros ("Hike,Nature,Budget", etc.)
	Tags string `gorm:"type:text" json:"tags"`

	// Duración estimada del viaje en días
	DurationDays int `json:"duration_days"`

	// Nivel de presupuesto ("$", "$$", "$$$")
	BudgetLevel string `gorm:"size:20" json:"budget_level"`

	// Conteo de favoritos (no es columna real, solo salida de API)
	FavoritesCount int `gorm:"-" json:"favorites_count"`

	User  User  `gorm:"foreignKey:UserID;references:ID"  json:"user"`
	Place Place `gorm:"foreignKey:PlaceID;references:ID" json:"place"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
