package models

import (
	"time"

	"gorm.io/gorm"
)

// SupportTopic represents the support_topics table in the database.
// This model is used by GORM to map to the 'support_topics' table.
type SupportTopic struct {
	gorm.Model
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Title     string    `gorm:"not null" json:"title"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	Icon      string    `json:"icon"` // Icon name for mobile
	Order     int       `gorm:"default:0" json:"order"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}