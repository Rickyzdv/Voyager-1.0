// internal/models/contact_message.go
package models

import "time"

type ContactMessage struct {
	ID string `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`

	Name    string `gorm:"column:nombre;size:120;not null" json:"name"`
	Email   string `gorm:"column:email;size:160;not null" json:"email"`
	Subject string `gorm:"column:asunto;size:180" json:"subject"`

	Message string `gorm:"column:mensaje;type:text;not null" json:"message"`

	AcceptsPolicy bool `gorm:"column:acepto_politica;not null" json:"accepts_policy"`

	CreatedAt time.Time `gorm:"column:creado_en;autoCreateTime" json:"created_at"`
}
