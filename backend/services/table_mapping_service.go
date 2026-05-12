package services

import (
	"data-sampling-tool/models"
	"data-sampling-tool/repositories"
	"log"
)

type TableMappingService interface {
	Create(tableMapping *models.TableMapping) error
	Update(tableMapping *models.TableMapping) error
	Delete(id uint) error
	DeleteByDataSourceID(dataSourceID uint) error
	FindByID(id uint) (*models.TableMapping, error)
	FindByDataSourceID(dataSourceID uint) ([]models.TableMapping, error)
	FindByDataSourceIDAndTableName(dataSourceID uint, tableName string) (*models.TableMapping, error)
	FindAll(page, pageSize int) ([]models.TableMapping, int64, error)
}

type tableMappingService struct {
	repo repositories.TableMappingRepository
}

func NewTableMappingService() TableMappingService {
	return &tableMappingService{
		repo: repositories.NewTableMappingRepository(),
	}
}

func (s *tableMappingService) Create(tableMapping *models.TableMapping) error {
	log.Printf("创建表映射: 数据源ID=%d, 表名=%s", tableMapping.DataSourceID, tableMapping.TableRealName)
	err := s.repo.Create(tableMapping)
	if err != nil {
		log.Printf("创建表映射失败: %v", err)
		return err
	}
	log.Printf("成功创建表映射: ID=%d", tableMapping.ID)
	return nil
}

func (s *tableMappingService) Update(tableMapping *models.TableMapping) error {
	log.Printf("更新表映射: ID=%d, 表名=%s", tableMapping.ID, tableMapping.TableRealName)
	err := s.repo.Update(tableMapping)
	if err != nil {
		log.Printf("更新表映射失败: %v", err)
		return err
	}
	log.Printf("成功更新表映射: ID=%d", tableMapping.ID)
	return nil
}

func (s *tableMappingService) Delete(id uint) error {
	log.Printf("删除表映射: ID=%d", id)
	err := s.repo.Delete(id)
	if err != nil {
		log.Printf("删除表映射失败: %v", err)
		return err
	}
	log.Printf("成功删除表映射: ID=%d", id)
	return nil
}

func (s *tableMappingService) FindByID(id uint) (*models.TableMapping, error) {
	log.Printf("查询表映射: ID=%d", id)
	tableMapping, err := s.repo.FindByID(id)
	if err != nil {
		log.Printf("查询表映射失败: %v", err)
		return nil, err
	}
	return tableMapping, nil
}

func (s *tableMappingService) FindByDataSourceID(dataSourceID uint) ([]models.TableMapping, error) {
	log.Printf("查询数据源的表映射: 数据源ID=%d", dataSourceID)
	tableMappings, err := s.repo.FindByDataSourceID(dataSourceID)
	if err != nil {
		log.Printf("查询表映射失败: %v", err)
		return nil, err
	}
	log.Printf("成功查询表映射，共%d条", len(tableMappings))
	return tableMappings, nil
}

func (s *tableMappingService) FindByDataSourceIDAndTableName(dataSourceID uint, tableName string) (*models.TableMapping, error) {
	log.Printf("查询表映射: 数据源ID=%d, 表名=%s", dataSourceID, tableName)
	tableMapping, err := s.repo.FindByDataSourceIDAndTableName(dataSourceID, tableName)
	if err != nil {
		log.Printf("查询表映射失败: %v", err)
		return nil, err
	}
	return tableMapping, nil
}

func (s *tableMappingService) FindAll(page, pageSize int) ([]models.TableMapping, int64, error) {
	log.Printf("查询所有表映射: 页码=%d, 每页=%d", page, pageSize)
	tableMappings, total, err := s.repo.FindAll(page, pageSize)
	if err != nil {
		log.Printf("查询表映射失败: %v", err)
		return nil, 0, err
	}
	log.Printf("成功查询表映射，共%d条", total)
	return tableMappings, total, nil
}

func (s *tableMappingService) DeleteByDataSourceID(dataSourceID uint) error {
	log.Printf("删除数据源的所有表映射: 数据源ID=%d", dataSourceID)
	err := s.repo.DeleteByDataSourceID(dataSourceID)
	if err != nil {
		log.Printf("删除表映射失败: %v", err)
		return err
	}
	log.Printf("成功删除数据源的所有表映射: 数据源ID=%d", dataSourceID)
	return nil
}
