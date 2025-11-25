package models

import "time"

type Comment struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	UserID       uint   `gorm:"not null"    json:"user_id"`
	ExperienceID uint   `gorm:"not null"    json:"experience_id"`
	Content      string `gorm:"type:text;not null" json:"content"`

	User       User       `gorm:"foreignKey:UserID;references:ID"       json:"user"`
	Experience Experience `gorm:"foreignKey:ExperienceID;references:ID" json:"-"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
