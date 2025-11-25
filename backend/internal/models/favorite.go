package models

import "time"

type Favorite struct {
	ID           uint  `gorm:"primaryKey"          json:"id"`
	UserID       uint  `gorm:"not null"            json:"user_id"`
	PlaceID      *uint `json:"place_id"`
	ExperienceID *uint `json:"experience_id"`
	TripID       *uint `json:"trip_id"`

	User       User        `gorm:"foreignKey:UserID;references:ID"       json:"user"`
	Place      *Place      `gorm:"foreignKey:PlaceID;references:ID"      json:"place,omitempty"`
	Experience *Experience `gorm:"foreignKey:ExperienceID;references:ID" json:"experience,omitempty"`
	Trip       *Trip       `gorm:"foreignKey:TripID;references:ID"       json:"trip,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}
