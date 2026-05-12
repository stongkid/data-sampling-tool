package models

import "time"

// CodeTable 码表模型
type CodeTable struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	FieldName  string    `json:"field_name" gorm:"size:100;not null;comment:字段名"`
	CodeValue  string    `json:"code_value" gorm:"size:50;not null;comment:代码值"`
	CodeName   string    `json:"code_name" gorm:"size:200;not null;comment:代码名称"`
	CreateTime time.Time `json:"create_time" gorm:"autoCreateTime"`
	UpdateTime time.Time `json:"update_time" gorm:"autoUpdateTime"`
}

// TableName 指定表名
func (CodeTable) TableName() string {
	return "code_table"
}
