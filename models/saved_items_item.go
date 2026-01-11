package models

import (
	"time"

	"gorm.io/gorm"
)

type SavedItemsList struct {
	gorm.Model
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	SavedItemsID  uint64    `gorm:"not null" json:"saved_items_id"`
	ProductItemID uint64    `gorm:"not null" json:"product_item_id"`
	Quantity      int       `gorm:"not null;default:1" json:"quantity"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Canvas layout fields for outfit creation
	PositionX float64 `gorm:"type:decimal(10,2);default:0" json:"position_x"`
	PositionY float64 `gorm:"type:decimal(10,2);default:0" json:"position_y"`
	Scale     float64 `gorm:"type:decimal(10,4);default:1" json:"scale"`
	Rotation  float64 `gorm:"type:decimal(10,2);default:0" json:"rotation"`
	ZIndex    int     `gorm:"default:0" json:"z_index"`

	// Relationships
	SavedItems  SavedItems  `gorm:"foreignKey:SavedItemsID;references:ID"`
	ProductItem ProductItem `gorm:"foreignKey:ProductItemID"`
}

func (SavedItemsList) TableName() string {
	return "saved_items_items"
}
