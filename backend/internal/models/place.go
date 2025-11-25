package models

import "time"

type Place struct {
	ID          uint    `gorm:"primaryKey" json:"id"`
	Name        string  `gorm:"size:150;not null" json:"name"`
	Country     string  `gorm:"size:100" json:"country"`
	City        string  `gorm:"size:100" json:"city"`
	Description string  `gorm:"type:text" json:"description"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`

	// Nueva: ruta/URL de imagen para tarjetas y mapa
	ImagePath string `gorm:"type:text" json:"image_path"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
