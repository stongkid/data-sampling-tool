package repositories

import (
	"data-sampling-tool/models"
	"data-sampling-tool/utils"
)

// LLMConfigRepository LLM配置仓储接口
type LLMConfigRepository interface {
	Create(config *models.LLMConfig) error
	Update(config *models.LLMConfig) error
	Delete(id uint) error
	GetByID(id uint) (*models.LLMConfig, error)
	GetAll() ([]models.LLMConfig, error)
	GetActiveConfigs() ([]models.LLMConfig, error)
}

// llmConfigRepository LLM配置仓储实现
type llmConfigRepository struct{}

// NewLLMConfigRepository 创建LLM配置仓储实例
func NewLLMConfigRepository() LLMConfigRepository {
	return &llmConfigRepository{}
}

// Create 创建LLM配置
func (r *llmConfigRepository) Create(config *models.LLMConfig) error {
	return utils.DB.Create(config).Error
}

// Update 更新LLM配置
func (r *llmConfigRepository) Update(config *models.LLMConfig) error {
	return utils.DB.Save(config).Error
}

// Delete 删除LLM配置
func (r *llmConfigRepository) Delete(id uint) error {
	return utils.DB.Delete(&models.LLMConfig{}, id).Error
}

// GetByID 根据ID获取LLM配置
func (r *llmConfigRepository) GetByID(id uint) (*models.LLMConfig, error) {
	var config models.LLMConfig
	err := utils.DB.First(&config, id).Error
	if err != nil {
		return nil, err
	}
	return &config, nil
}

// GetAll 获取所有LLM配置
func (r *llmConfigRepository) GetAll() ([]models.LLMConfig, error) {
	var configs []models.LLMConfig
	err := utils.DB.Find(&configs).Error
	if err != nil {
		return nil, err
	}
	return configs, nil
}

// GetActiveConfigs 获取所有启用的LLM配置
func (r *llmConfigRepository) GetActiveConfigs() ([]models.LLMConfig, error) {
	var configs []models.LLMConfig
	err := utils.DB.Where("is_active = ?", true).Find(&configs).Error
	if err != nil {
		return nil, err
	}
	return configs, nil
}
