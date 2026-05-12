package services

import (
	"data-sampling-tool/models"
	"data-sampling-tool/repositories"
	"data-sampling-tool/utils"
	"log"
)

type DataSourceService interface {
	Create(dataSource *models.DataSource) error
	Update(dataSource *models.DataSource) error
	Delete(id uint) error
	FindByID(id uint) (*models.DataSource, error)
	FindAll(page, pageSize int) ([]models.DataSource, int64, error)
	TestConnection(dataSource *models.DataSource) error
	GetTables(dataSource *models.DataSource) ([]models.TableInfo, error)
	GetFields(dataSource *models.DataSource, tableName string) ([]models.FieldInfo, error)
}

type dataSourceService struct {
	repo repositories.DataSourceRepository
}

func NewDataSourceService() DataSourceService {
	return &dataSourceService{
		repo: repositories.NewDataSourceRepository(),
	}
}

func (s *dataSourceService) Create(dataSource *models.DataSource) error {
	return s.repo.Create(dataSource)
}

func (s *dataSourceService) Update(dataSource *models.DataSource) error {
	return s.repo.Update(dataSource)
}

func (s *dataSourceService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *dataSourceService) FindByID(id uint) (*models.DataSource, error) {
	return s.repo.FindByID(id)
}

func (s *dataSourceService) FindAll(page, pageSize int) ([]models.DataSource, int64, error) {
	return s.repo.FindAll(page, pageSize)
}

func (s *dataSourceService) TestConnection(dataSource *models.DataSource) error {
	return utils.TestDatabaseConnection(dataSource)
}

func (s *dataSourceService) GetTables(dataSource *models.DataSource) ([]models.TableInfo, error) {
	tables, err := utils.GetDatabaseTables(dataSource)
	if err != nil {
		log.Printf("获取表列表失败: %v", err)
		return nil, err
	}
	log.Printf("成功获取表列表，共%d个表", len(tables))
	return tables, nil
}

func (s *dataSourceService) GetFields(dataSource *models.DataSource, tableName string) ([]models.FieldInfo, error) {
	fields, err := utils.GetTableFields(dataSource, tableName)
	if err != nil {
		log.Printf("获取字段信息失败: %v", err)
		return nil, err
	}
	log.Printf("成功获取字段信息，共%d个字段", len(fields))
	return fields, nil
}
