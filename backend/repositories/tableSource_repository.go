package repositories

import (
	"data-sampling-tool/models"
	"data-sampling-tool/utils"
)

// TableSourceRepository 表数据源仓库接口
type TableSourceRepository interface {
	Create(tableSource *models.TableSource) error
	GetByTaskID(taskID uint) ([]models.TableSource, error)
	DeleteByTaskID(taskID uint) error
}

// tableSourceRepository 表数据源仓库实现
type tableSourceRepository struct{}

// NewTableSourceRepository 创建表数据源仓库实例
func NewTableSourceRepository() TableSourceRepository {
	return &tableSourceRepository{}
}

// Create 创建表数据源
func (r *tableSourceRepository) Create(tableSource *models.TableSource) error {
	return utils.DB.Create(tableSource).Error
}

// GetByTaskID 根据任务ID获取表数据源列表
func (r *tableSourceRepository) GetByTaskID(taskID uint) ([]models.TableSource, error) {
	var tableSources []models.TableSource
	err := utils.DB.Where("task_id = ?", taskID).Find(&tableSources).Error
	if err != nil {
		return nil, err
	}
	return tableSources, nil
}

// DeleteByTaskID 根据任务ID删除表数据源
func (r *tableSourceRepository) DeleteByTaskID(taskID uint) error {
	return utils.DB.Where("task_id = ?", taskID).Delete(&models.TableSource{}).Error
}