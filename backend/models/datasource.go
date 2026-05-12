package models

import "time"

type DataSource struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Name         string    `gorm:"size:100;not null" json:"name"`
	DBType       string    `gorm:"size:20;not null;column:db_type" json:"db_type"`
	Host         string    `gorm:"size:255;not null" json:"host"`
	Port         int       `gorm:"not null" json:"port"`
	Database     string    `gorm:"size:100;not null" json:"database"`
	Username     string    `gorm:"size:100;not null" json:"username"`
	Password     string    `gorm:"size:255;not null" json:"password"`
	IsCodeSource bool      `gorm:"default:false" json:"is_code_source"` // 是否是码表数据源
	CreatedAt    time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt    time.Time `gorm:"not null" json:"updated_at"`
}

func (DataSource) TableName() string {
	return "data_sources"
}

// FieldInfo 字段信息结构体
type FieldInfo struct {
	FieldName string `json:"field_name"`
	FieldType string `json:"field_type"`
	Nullable  bool   `json:"nullable"`
	Comment   string `json:"comment"`
}

// TableInfo 表信息结构体
type TableInfo struct {
	TableName string `json:"table_name"`
	Comment   string `json:"comment"`
}
