package models

import "time"

// LLMConfig LLM配置模型
type LLMConfig struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"type:varchar(100);not null" json:"name"`
	Provider    string    `gorm:"type:varchar(50);not null" json:"provider"`
	APIKey      string    `gorm:"type:varchar(255)" json:"-"` // API密钥不返回给前端
	APIEndpoint string    `gorm:"type:varchar(255)" json:"api_endpoint"`
	ModelName   string    `gorm:"type:varchar(100);not null" json:"model_name"`
	Temperature float64   `gorm:"default:0.7" json:"temperature"`
	MaxTokens   int       `gorm:"default:4096" json:"max_tokens"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// LLMConfigRequest LLM配置请求模型
type LLMConfigRequest struct {
	Name        string  `json:"name" binding:"required"`
	Provider    string  `json:"provider" binding:"required"`
	APIKey      string  `json:"api_key"`
	APIEndpoint string  `json:"api_endpoint"`
	ModelName   string  `json:"model_name" binding:"required"`
	Temperature float64 `json:"temperature"`
	MaxTokens   int     `json:"max_tokens"`
	IsActive    *bool   `json:"is_active"`
}

// SmartParseRequest 智能解析请求模型
type SmartParseRequest struct {
	Query         string `json:"query" binding:"required"`
	LLMConfigID   uint   `json:"llm_config_id" binding:"required"`
	DataSourceIDs []uint `json:"data_source_ids"`
}

// SmartParseResult 智能解析结果模型
type SmartParseResult struct {
	DataSourceID uint               `json:"data_source_id"`
	TableSources []TableSourceParse `json:"table_sources"`
	Filters      []FilterCondition  `json:"filters"`
	SampleCount  int                `json:"sample_count"`
	Explanation  string             `json:"explanation"`
}

// TableSourceParse 表数据源解析结果
type TableSourceParse struct {
	TableName      string   `json:"table_name"`
	JoinType       string   `json:"join_type"`
	JoinOn         string   `json:"join_on"`
	SelectedFields []string `json:"selected_fields"` // 选中的字段列表
}

// DataSourceMatchResult 数据源匹配结果（第一层）
type DataSourceMatchResult struct {
	DataSourceID   uint    `json:"data_source_id"`
	DataSourceName string  `json:"data_source_name"`
	Reason         string  `json:"reason"`
	Confidence     float64 `json:"confidence"`
}

// TableMatchResult 表匹配结果（第二层）
type TableMatchResult struct {
	TableName   string  `json:"table_name"`
	Description string  `json:"description"`
	IsMainTable bool    `json:"is_main_table"`       // 是否是主表
	JoinType    string  `json:"join_type,omitempty"` // JOIN类型：LEFT, INNER, RIGHT
	JoinOn      string  `json:"join_on,omitempty"`   // JOIN条件，如 "t1.id = t2.company_id"
	Reason      string  `json:"reason"`
	Confidence  float64 `json:"confidence"`
}

// FieldMatchResult 字段匹配结果（第三层）
type FieldMatchResult struct {
	TableName  string      `json:"table_name"` // 所属表名
	FieldName  string      `json:"field_name"`
	FieldType  string      `json:"field_type"`
	Comment    string      `json:"comment"`
	Operator   string      `json:"operator"` // 操作符：=, !=, >, <, >=, <=, LIKE, IN, BETWEEN
	Value      interface{} `json:"value"`    // 筛选值（支持字符串或数组）
	Reason     string      `json:"reason"`
	Confidence float64     `json:"confidence"`
}

// KeyFieldInfo 关键字段信息（用于表关联）
type KeyFieldInfo struct {
	FieldName string `json:"field_name"` // 字段名
	FieldType string `json:"field_type"` // 字段类型
	IsPrimary bool   `json:"is_primary"` // 是否是主键
	Comment   string `json:"comment"`    // 字段说明
}

// TableInfoForMatch 用于表匹配的表信息
type TableInfoForMatch struct {
	TableName   string              `json:"table_name"`   // 表名
	Description string              `json:"description"`  // 表描述
	KeyFields   []KeyFieldInfo      `json:"key_fields"`   // 关键字段列表（主键、外键、常用关联字段）
	AllFields   []FieldInfoForMatch `json:"all_fields"`   // 所有字段列表（含注释，帮助LLM选表）
}

// FieldInfoForMatch 用于字段匹配的字段信息
type FieldInfoForMatch struct {
	FieldName string `json:"field_name"`
	FieldType string `json:"field_type"`
	Comment   string `json:"comment"`
}

// LLMProviderInfo LLM提供商信息
type LLMProviderInfo struct {
	Value      string   `json:"value"`
	Label      string   `json:"label"`
	DefaultURL string   `json:"default_url"`
	Models     []string `json:"models"`
}

// GetProviderInfo 获取所有提供商信息
func GetProviderInfo() []LLMProviderInfo {
	return []LLMProviderInfo{
		{
			Value:      "deepseek",
			Label:      "DeepSeek",
			DefaultURL: "https://api.deepseek.com/chat/completions",
			Models:     []string{"deepseek-chat", "deepseek-reasoner"},
		},
		{
			Value:      "zhipu",
			Label:      "智谱AI",
			DefaultURL: "https://open.bigmodel.cn/api/paas/v4/chat/completions",
			Models:     []string{"glm-5", "glm-5-turbo", "glm-4.7", "glm-4.7-flash", "glm-4.6", "glm-4.5", "glm-4.5-air", "glm-4.5-flash"},
		},
	}
}
