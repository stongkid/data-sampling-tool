package repositories

import (
	"data-sampling-tool/models"
	"data-sampling-tool/utils"
)

// CodeTableRepository 码表仓库接口
type CodeTableRepository interface {
	FindByFieldNameAndCodeName(fieldName, codeName string) (*models.CodeTable, error)
	FindByFieldName(fieldName string) ([]models.CodeTable, error)
	Create(codeTable *models.CodeTable) error
}

// codeTableRepository 码表仓库实现
type codeTableRepository struct {
}

// NewCodeTableRepository 创建码表仓库实例
func NewCodeTableRepository() CodeTableRepository {
	return &codeTableRepository{}
}

// FindByFieldNameAndCodeName 根据字段名和代码名称查询码表
func (r *codeTableRepository) FindByFieldNameAndCodeName(fieldName, codeName string) (*models.CodeTable, error) {
	var codeTable models.CodeTable
	err := utils.DB.Where("field_name = ? AND code_name = ?", fieldName, codeName).First(&codeTable).Error
	if err != nil {
		return nil, err
	}
	return &codeTable, nil
}

// FindByFieldName 根据字段名查询所有码表记录
func (r *codeTableRepository) FindByFieldName(fieldName string) ([]models.CodeTable, error) {
	var codeTables []models.CodeTable
	err := utils.DB.Where("field_name = ?", fieldName).Find(&codeTables).Error
	if err != nil {
		return nil, err
	}
	return codeTables, nil
}

// Create 创建码表记录
func (r *codeTableRepository) Create(codeTable *models.CodeTable) error {
	return utils.DB.Create(codeTable).Error
}
