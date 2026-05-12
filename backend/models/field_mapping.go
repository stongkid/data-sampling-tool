package models

import "time"

type FieldMapping struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	TableMappingID uint      `gorm:"not null;index" json:"table_mapping_id"`
	FieldName      string    `gorm:"size:255;not null" json:"field_name"`
	FieldType      string    `gorm:"size:100" json:"field_type"`
	Description    string    `gorm:"type:text" json:"description"`
	IsKeyField     bool      `gorm:"default:false" json:"is_key_field"`
	CreatedAt      time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt      time.Time `gorm:"not null" json:"updated_at"`
}

func (FieldMapping) TableName() string {
	return "field_mappings"
}
