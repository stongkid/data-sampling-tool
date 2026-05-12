package models

import "time"

type TableMapping struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	DataSourceID  uint      `gorm:"not null;index" json:"data_source_id"`
	TableRealName string    `gorm:"size:255;not null;column:table_name" json:"table_name"`
	Description   string    `gorm:"type:text" json:"description"`
	CreatedAt     time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt     time.Time `gorm:"not null" json:"updated_at"`
}

func (TableMapping) TableName() string {
	return "table_mappings"
}
