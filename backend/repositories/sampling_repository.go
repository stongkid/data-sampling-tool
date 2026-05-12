package repositories

import (
	"data-sampling-tool/models"
	"data-sampling-tool/utils"
)

// SamplingRepository 抽样任务仓库接口
type SamplingRepository interface {
	Create(task *models.SamplingTask) error
	GetByID(id uint) (*models.SamplingTask, error)
	GetAll() ([]models.SamplingTask, error)
	Update(task *models.SamplingTask) error
	Delete(id uint) error
}

// samplingRepository 抽样任务仓库实现
type samplingRepository struct{}

// NewSamplingRepository 创建抽样任务仓库实例
func NewSamplingRepository() SamplingRepository {
	return &samplingRepository{}
}

// Create 创建抽样任务
func (r *samplingRepository) Create(task *models.SamplingTask) error {
	return utils.DB.Create(task).Error
}

// GetByID 根据ID获取抽样任务
func (r *samplingRepository) GetByID(id uint) (*models.SamplingTask, error) {
	var task models.SamplingTask
	err := utils.DB.Preload("TableSources").First(&task, id).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// GetAll 获取所有抽样任务
func (r *samplingRepository) GetAll() ([]models.SamplingTask, error) {
	var tasks []models.SamplingTask
	err := utils.DB.Preload("TableSources").Find(&tasks).Error
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

// Update 更新抽样任务
func (r *samplingRepository) Update(task *models.SamplingTask) error {
	return utils.DB.Save(task).Error
}

// Delete 删除抽样任务
func (r *samplingRepository) Delete(id uint) error {
	return utils.DB.Delete(&models.SamplingTask{}, id).Error
}