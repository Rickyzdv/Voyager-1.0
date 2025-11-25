package models

import "time"

type Marker struct {
	ID      uint    `gorm:"primaryKey"        json:"id"`
	UserID  uint    `gorm:"not null"          json:"user_id"`
	PlaceID *uint   `json:"place_id,omitempty"`
	Lat     float64 `gorm:"not null"         json:"lat"`
	Lng     float64 `gorm:"not null"         json:"lng"`
	Note    string  `gorm:"type:text"         json:"note"`

	User  User   `gorm:"foreignKey:UserID;references:ID"   json:"user"`
	Place *Place `gorm:"foreignKey:PlaceID;references:ID"  json:"place,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
