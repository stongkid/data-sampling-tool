package services

import (
	"data-sampling-tool/models"
	"data-sampling-tool/repositories"
	"log"
)

type FieldMappingService interface {
	Create(fieldMapping *models.FieldMapping) error
	Update(fieldMapping *models.FieldMapping) error
	Delete(id uint) error
	FindByID(id uint) (*models.FieldMapping, error)
	FindByTableMappingID(tableMappingID uint) ([]models.FieldMapping, error)
	FindByTableMappingIDAndFieldName(tableMappingID uint, fieldName string) (*models.FieldMapping, error)
	FindAll(page, pageSize int) ([]models.FieldMapping, int64, error)
}

type fieldMappingService struct {
	repo repositories.FieldMappingRepository
}

func NewFieldMappingService() FieldMappingService {
	return &fieldMappingService{
		repo: repositories.NewFieldMappingRepository(),
	}
}

func (s *fieldMappingService) Create(fieldMapping *models.FieldMapping) error {
	log.Printf("创建字段映射: 表映射ID=%d, 字段名=%s", fieldMapping.TableMappingID, fieldMapping.FieldName)
	err := s.repo.Create(fieldMapping)
	if err != nil {
		log.Printf("创建字段映射失败: %v", err)
		return err
	}
	log.Printf("成功创建字段映射: ID=%d", fieldMapping.ID)
	return nil
}

func (s *fieldMappingService) Update(fieldMapping *models.FieldMapping) error {
	log.Printf("更新字段映射: ID=%d, 字段名=%s", fieldMapping.ID, fieldMapping.FieldName)
	err := s.repo.Update(fieldMapping)
	if err != nil {
		log.Printf("更新字段映射失败: %v", err)
		return err
	}
	log.Printf("成功更新字段映射: ID=%d", fieldMapping.ID)
	return nil
}

func (s *fieldMappingService) Delete(id uint) error {
	log.Printf("删除字段映射: ID=%d", id)
	err := s.repo.Delete(id)
	if err != nil {
		log.Printf("删除字段映射失败: %v", err)
		return err
	}
	log.Printf("成功删除字段映射: ID=%d", id)
	return nil
}

func (s *fieldMappingService) FindByID(id uint) (*models.FieldMapping, error) {
	log.Printf("查询字段映射: ID=%d", id)
	fieldMapping, err := s.repo.FindByID(id)
	if err != nil {
		log.Printf("查询字段映射失败: %v", err)
		return nil, err
	}
	return fieldMapping, nil
}

func (s *fieldMappingService) FindByTableMappingID(tableMappingID uint) ([]models.FieldMapping, error) {
	log.Printf("查询表映射的字段映射: 表映射ID=%d", tableMappingID)
	fieldMappings, err := s.repo.FindByTableMappingID(tableMappingID)
	if err != nil {
		log.Printf("查询字段映射失败: %v", err)
		return nil, err
	}
	log.Printf("成功查询字段映射，共%d条", len(fieldMappings))
	return fieldMappings, nil
}

func (s *fieldMappingService) FindByTableMappingIDAndFieldName(tableMappingID uint, fieldName string) (*models.FieldMapping, error) {
	log.Printf("查询字段映射: 表映射ID=%d, 字段名=%s", tableMappingID, fieldName)
	fieldMapping, err := s.repo.FindByTableMappingIDAndFieldName(tableMappingID, fieldName)
	if err != nil {
		log.Printf("查询字段映射失败: %v", err)
		return nil, err
	}
	return fieldMapping, nil
}

func (s *fieldMappingService) FindAll(page, pageSize int) ([]models.FieldMapping, int64, error) {
	log.Printf("查询所有字段映射: 页码=%d, 每页=%d", page, pageSize)
	fieldMappings, total, err := s.repo.FindAll(page, pageSize)
	if err != nil {
		log.Printf("查询字段映射失败: %v", err)
		return nil, 0, err
	}
	log.Printf("成功查询字段映射，共%d条", total)
	return fieldMappings, total, nil
}
