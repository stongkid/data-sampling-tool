package repositories

import (
	"data-sampling-tool/models"
	"data-sampling-tool/utils"
	"errors"
	"gorm.io/gorm"
)

type FieldMappingRepository interface {
	Create(fieldMapping *models.FieldMapping) error
	Update(fieldMapping *models.FieldMapping) error
	Delete(id uint) error
	FindByID(id uint) (*models.FieldMapping, error)
	FindByTableMappingID(tableMappingID uint) ([]models.FieldMapping, error)
	FindByTableMappingIDAndFieldName(tableMappingID uint, fieldName string) (*models.FieldMapping, error)
	FindAll(page, pageSize int) ([]models.FieldMapping, int64, error)
}

type fieldMappingRepository struct {
	db *gorm.DB
}

func NewFieldMappingRepository() FieldMappingRepository {
	return &fieldMappingRepository{
		db: utils.DB,
	}
}

func (r *fieldMappingRepository) Create(fieldMapping *models.FieldMapping) error {
	return r.db.Create(fieldMapping).Error
}

func (r *fieldMappingRepository) Update(fieldMapping *models.FieldMapping) error {
	return r.db.Save(fieldMapping).Error
}

func (r *fieldMappingRepository) Delete(id uint) error {
	return r.db.Delete(&models.FieldMapping{}, id).Error
}

func (r *fieldMappingRepository) FindByID(id uint) (*models.FieldMapping, error) {
	var fieldMapping models.FieldMapping
	err := r.db.First(&fieldMapping, id).Error
	if err != nil {
		return nil, err
	}
	return &fieldMapping, nil
}

func (r *fieldMappingRepository) FindByTableMappingID(tableMappingID uint) ([]models.FieldMapping, error) {
	var fieldMappings []models.FieldMapping
	err := r.db.Where("table_mapping_id = ?", tableMappingID).Find(&fieldMappings).Error
	if err != nil {
		return nil, err
	}
	return fieldMappings, nil
}

func (r *fieldMappingRepository) FindByTableMappingIDAndFieldName(tableMappingID uint, fieldName string) (*models.FieldMapping, error) {
	var fieldMapping models.FieldMapping
	err := r.db.Where("table_mapping_id = ? AND field_name = ?", tableMappingID, fieldName).First(&fieldMapping).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &fieldMapping, nil
}

func (r *fieldMappingRepository) FindAll(page, pageSize int) ([]models.FieldMapping, int64, error) {
	var fieldMappings []models.FieldMapping
	var total int64

	offset := (page - 1) * pageSize

	err := r.db.Model(&models.FieldMapping{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.Offset(offset).Limit(pageSize).Find(&fieldMappings).Error
	if err != nil {
		return nil, 0, err
	}

	return fieldMappings, total, nil
}
