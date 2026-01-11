package models

import (
	"time"

	"gorm.io/gorm"
)

// Brand represents the brands table in the database.
// This model is used by GORM to map to the 'brands' table.
type Brand struct {
	gorm.Model
	ID            uint64  `gorm:"primaryKey;autoIncrement" json:"id"`
	Name          string  `gorm:"not null" json:"name"`
	Description   string  `gorm:"not null" json:"description"`
	Rating        float64 `gorm:"default:0.0" json:"rating"`
	Reviewer      uint    `gorm:"default:0" json:"reviewer"`
	LogoURL       string  `gorm:"type:text" json:"logo_url"`
	WebsiteURL    string  `json:"website_url"`
	TotalProducts uint    `gorm:"default:0" json:"total_products"`

	// Multi-platform links for UMKM
	WhatsAppNumber string `gorm:"size:20" json:"whatsapp_number"`
	InstagramURL   string `gorm:"size:255" json:"instagram_url"`
	TokopediaURL   string `gorm:"size:255" json:"tokopedia_url"`
	ShopeeURL      string `gorm:"size:255" json:"shopee_url"`

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relationships
	Products []Product `gorm:"foreignKey:BrandID"`
}
