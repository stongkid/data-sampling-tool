package models

import "time"

// SamplingStrategy 抽样策略枚举
type SamplingStrategy string

const (
	StrategyAuto       SamplingStrategy = "auto"        // 自动选择（根据数据量）
	StrategyOffset     SamplingStrategy = "offset"      // 偏移量方式（千万级以下）
	StrategyPrimaryKey SamplingStrategy = "primary_key" // 主键范围方式（亿级，推荐）
	StrategyRandomID   SamplingStrategy = "random_id"   // 随机ID方式（亿级，ID连续时）
)

// TableSource 表数据源配置（用于多表抽样）
type TableSource struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	TaskID       uint      `gorm:"not null" json:"task_id"`
	DataSourceID uint      `gorm:"not null" json:"data_source_id"`
	TableName    string    `gorm:"type:varchar(255);not null" json:"table_name"`
	JoinType     string    `gorm:"type:varchar(50);default:left" json:"join_type"`
	JoinOn       string    `gorm:"type:text" json:"join_on"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// SamplingTask 抽样任务模型
type SamplingTask struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"type:varchar(255);not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	SampleCount int       `gorm:"default:100;not null" json:"sample_count"`
	Filters     string    `gorm:"type:text" json:"filters"`
	CustomSQL   string    `gorm:"type:text" json:"custom_sql,omitempty"`
	Strategy    string    `gorm:"type:varchar(50);default:auto" json:"strategy"`
	Status      string    `gorm:"type:varchar(50);default:pending" json:"status"`
	Result      string    `gorm:"type:text" json:"result"`
	CreatedAt   time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt   time.Time `gorm:"not null" json:"updated_at"`

	TableSources []TableSource `gorm:"foreignKey:TaskID" json:"table_sources,omitempty"`
}

// FilterCondition 筛选条件模型
type FilterCondition struct {
	Field    string      `json:"field"`
	Operator string      `json:"operator"`
	Value    interface{} `json:"value"`
	Logic    string      `json:"logic,omitempty"`
}

// SamplingRequest 抽样请求模型
type SamplingRequest struct {
	Name         string               `json:"name"`
	Description  string               `json:"description"`
	SampleCount  int                  `json:"sample_count"`
	Filters      []FilterCondition    `json:"filters"`
	TableSources []TableSourceRequest `json:"table_sources"`
	CustomSQL    string               `json:"custom_sql,omitempty"`
	Strategy     string               `json:"strategy,omitempty"`
}

// TableSourceRequest 表数据源请求模型
type TableSourceRequest struct {
	DataSourceID uint   `json:"data_source_id"`
	TableName    string `json:"table_name"`
	JoinType     string `json:"join_type"`
	JoinOn       string `json:"join_on"`
}
