package repositories

import (
	"data-sampling-tool/models"
	"data-sampling-tool/utils"
	"errors"
	"gorm.io/gorm"
)

type TableMappingRepository interface {
	Create(tableMapping *models.TableMapping) error
	Update(tableMapping *models.TableMapping) error
	Delete(id uint) error
	DeleteByDataSourceID(dataSourceID uint) error
	FindByID(id uint) (*models.TableMapping, error)
	FindByDataSourceID(dataSourceID uint) ([]models.TableMapping, error)
	FindByDataSourceIDAndTableName(dataSourceID uint, tableName string) (*models.TableMapping, error)
	FindAll(page, pageSize int) ([]models.TableMapping, int64, error)
}

type tableMappingRepository struct {
	db *gorm.DB
}

func NewTableMappingRepository() TableMappingRepository {
	return &tableMappingRepository{
		db: utils.DB,
	}
}

func (r *tableMappingRepository) Create(tableMapping *models.TableMapping) error {
	return r.db.Create(tableMapping).Error
}

func (r *tableMappingRepository) Update(tableMapping *models.TableMapping) error {
	return r.db.Save(tableMapping).Error
}

func (r *tableMappingRepository) Delete(id uint) error {
	return r.db.Delete(&models.TableMapping{}, id).Error
}

func (r *tableMappingRepository) FindByID(id uint) (*models.TableMapping, error) {
	var tableMapping models.TableMapping
	err := r.db.First(&tableMapping, id).Error
	if err != nil {
		return nil, err
	}
	return &tableMapping, nil
}

func (r *tableMappingRepository) FindByDataSourceID(dataSourceID uint) ([]models.TableMapping, error) {
	var tableMappings []models.TableMapping
	err := r.db.Where("data_source_id = ?", dataSourceID).Find(&tableMappings).Error
	if err != nil {
		return nil, err
	}
	return tableMappings, nil
}

func (r *tableMappingRepository) DeleteByDataSourceID(dataSourceID uint) error {
	err := r.db.Where("data_source_id = ?", dataSourceID).Delete(&models.TableMapping{}).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *tableMappingRepository) FindByDataSourceIDAndTableName(dataSourceID uint, tableName string) (*models.TableMapping, error) {
	var tableMapping models.TableMapping
	err := r.db.Where("data_source_id = ? AND table_name = ?", dataSourceID, tableName).First(&tableMapping).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &tableMapping, nil
}

func (r *tableMappingRepository) FindAll(page, pageSize int) ([]models.TableMapping, int64, error) {
	var tableMappings []models.TableMapping
	var total int64

	offset := (page - 1) * pageSize

	err := r.db.Model(&models.TableMapping{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.Offset(offset).Limit(pageSize).Find(&tableMappings).Error
	if err != nil {
		return nil, 0, err
	}

	return tableMappings, total, nil
}
