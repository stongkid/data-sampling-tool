package repositories

import (
	"data-sampling-tool/models"
	"data-sampling-tool/utils"
)

type DataSourceRepository interface {
	Create(dataSource *models.DataSource) error
	Update(dataSource *models.DataSource) error
	Delete(id uint) error
	FindByID(id uint) (*models.DataSource, error)
	FindAll(page, pageSize int) ([]models.DataSource, int64, error)
	FindCodeSource() (*models.DataSource, error) // 查找码表数据源
}

type dataSourceRepository struct {
}

func NewDataSourceRepository() DataSourceRepository {
	return &dataSourceRepository{}
}

func (r *dataSourceRepository) Create(dataSource *models.DataSource) error {
	return utils.DB.Create(dataSource).Error
}

func (r *dataSourceRepository) Update(dataSource *models.DataSource) error {
	return utils.DB.Save(dataSource).Error
}

func (r *dataSourceRepository) Delete(id uint) error {
	return utils.DB.Delete(&models.DataSource{}, id).Error
}

func (r *dataSourceRepository) FindByID(id uint) (*models.DataSource, error) {
	var dataSource models.DataSource
	err := utils.DB.First(&dataSource, id).Error
	return &dataSource, err
}

func (r *dataSourceRepository) FindAll(page, pageSize int) ([]models.DataSource, int64, error) {
	var dataSources []models.DataSource
	var total int64

	// 计算总数
	if err := utils.DB.Model(&models.DataSource{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := utils.DB.Offset(offset).Limit(pageSize).Find(&dataSources).Error; err != nil {
		return nil, 0, err
	}

	return dataSources, total, nil
}

// FindCodeSource 查找码表数据源
func (r *dataSourceRepository) FindCodeSource() (*models.DataSource, error) {
	var dataSource models.DataSource
	err := utils.DB.Where("is_code_source = ?", true).First(&dataSource).Error
	if err != nil {
		return nil, err
	}
	return &dataSource, nil
}
