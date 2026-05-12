package services

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

	"data-sampling-tool/config"
	"data-sampling-tool/models"
	"data-sampling-tool/repositories"
	"data-sampling-tool/utils"
)

type CodeTableService interface {
	// QueryCodeByName 根据名称查询code值
	QueryCodeByName(fieldName string, nameValue string) (string, error)

	// IsCodeField 判断字段是否是码表字段
	IsCodeField(fieldName string) bool
}

type codeTableService struct {
	dataSourceRepo   repositories.DataSourceRepository
	tableMappingRepo repositories.TableMappingRepository
}

// FieldMappings 字段映射
type FieldMappings struct {
	Code  string
	Name  string
	Level string
}

func NewCodeTableService() CodeTableService {
	return &codeTableService{
		dataSourceRepo:   repositories.NewDataSourceRepository(),
		tableMappingRepo: repositories.NewTableMappingRepository(),
	}
}

// getFieldMappingsList 获取字段映射配置列表
func (s *codeTableService) getFieldMappingsList() []FieldMappings {
	mappings := config.AppConfig.CodeTableFieldMappings
	if len(mappings) == 0 {
		log.Printf("未配置码表字段映射，使用默认配置")
		return []FieldMappings{
			{
				Code:  "code",
				Name:  "name",
				Level: "level",
			},
		}
	}

	result := make([]FieldMappings, len(mappings))
	for i, m := range mappings {
		result[i] = FieldMappings{
			Code:  m.Code,
			Name:  m.Name,
			Level: m.Level,
		}
	}

	log.Printf("成功加载 %d 组码表字段映射配置", len(result))
	return result
}

// IsCodeField 判断字段是否可能是码表字段
func (s *codeTableService) IsCodeField(fieldName string) bool {
	fieldNameUpper := strings.ToUpper(fieldName)

	// 地区类字段
	districtKeywords := []string{"DISTRICT", "REGION", "AREA", "PROVINCE", "CITY", "DOM"}
	for _, keyword := range districtKeywords {
		if strings.Contains(fieldNameUpper, keyword) {
			log.Printf("字段 %s 被识别为地区类码表字段", fieldName)
			return true
		}
	}

	// 状态类字段
	statusKeywords := []string{"STATUS", "STATE"}
	for _, keyword := range statusKeywords {
		if strings.Contains(fieldNameUpper, keyword) {
			log.Printf("字段 %s 被识别为状态类码表字段", fieldName)
			return true
		}
	}

	// 行业类字段
	industryKeywords := []string{"INDUSTRY", "TYPE", "CATEGORY"}
	for _, keyword := range industryKeywords {
		if strings.Contains(fieldNameUpper, keyword) {
			log.Printf("字段 %s 被识别为行业类码表字段", fieldName)
			return true
		}
	}

	// 其他
	otherKeywords := []string{"LEVEL", "GRADE", "CLASS"}
	for _, keyword := range otherKeywords {
		if strings.Contains(fieldNameUpper, keyword) {
			log.Printf("字段 %s 被识别为其他类码表字段", fieldName)
			return true
		}
	}

	return false
}

// QueryCodeByName 根据名称查询code值
func (s *codeTableService) QueryCodeByName(fieldName string, nameValue string) (string, error) {
	log.Printf("开始查询码表：字段名=%s，名称值=%s", fieldName, nameValue)

	// 1. 查找码表数据源
	codeSource, err := s.dataSourceRepo.FindCodeSource()
	if err != nil {
		log.Printf("查找码表数据源失败: %v", err)
		return "", fmt.Errorf("查找码表数据源失败: %v", err)
	}
	log.Printf("成功找到码表数据源: ID=%d, 名称=%s", codeSource.ID, codeSource.Name)

	// 2. 获取数据库连接
	db, err := utils.GetDatabaseConnection(codeSource)
	if err != nil {
		log.Printf("连接码表数据源失败: %v", err)
		return "", fmt.Errorf("连接码表数据源失败: %v", err)
	}
	defer db.Close()

	// 3. 查询码表数据源中的所有表映射
	tableMappings, err := s.tableMappingRepo.FindByDataSourceID(codeSource.ID)
	if err != nil {
		log.Printf("查询码表数据源的表映射失败: %v", err)
		return "", fmt.Errorf("查询码表数据源的表映射失败: %v", err)
	}
	log.Printf("码表数据源中共有 %d 张表", len(tableMappings))

	// 4. 根据字段名和表描述匹配最合适的码表
	tableName := s.matchCodeTable(fieldName, nameValue, tableMappings)
	log.Printf("匹配到的码表名为: %s", tableName)

	// 5. 获取字段映射配置列表，按顺序尝试
	fieldMappingsList := s.getFieldMappingsList()

	// 6. 按优先级顺序尝试每组字段映射
	for i, fieldMappings := range fieldMappingsList {
		log.Printf("尝试第 %d 组字段映射: code=%s, name=%s", i+1, fieldMappings.Code, fieldMappings.Name)

		code, err := s.tryQueryWithFieldMappings(db, tableName, nameValue, &fieldMappings)
		if err == nil && code != "" {
			log.Printf("使用第 %d 组字段映射查询成功（表=%s，值=%s，code=%s）", i+1, tableName, nameValue, code)
			return code, nil
		}

		log.Printf("第 %d 组字段映射查询失败: %v", i+1, err)
	}

	return "", fmt.Errorf("所有字段映射组合都查询失败")
}

// tryQueryWithFieldMappings 使用指定的字段映射尝试查询
func (s *codeTableService) tryQueryWithFieldMappings(db *sql.DB, tableName string, nameValue string, fieldMappings *FieldMappings) (string, error) {
	var code string
	query := fmt.Sprintf("SELECT `%s` FROM `%s` WHERE `%s` LIKE ? OR `%s` = ? LIMIT 1",
		fieldMappings.Code, tableName, fieldMappings.Name, fieldMappings.Name)
	err := db.QueryRow(query, "%"+nameValue+"%", nameValue).Scan(&code)
	if err != nil {
		return "", err
	}
	return code, nil
}

// matchCodeTable 根据字段名、用户输入值和表的描述名称匹配最合适的码表
func (s *codeTableService) matchCodeTable(fieldName string, nameValue string, tableMappings []models.TableMapping) string {
	fieldNameUpper := strings.ToUpper(fieldName)
	nameValueUpper := strings.ToUpper(nameValue)

	// 1. 根据表的描述名称匹配
	for _, tm := range tableMappings {
		descUpper := strings.ToUpper(tm.Description)

		// 状态类
		if strings.Contains(fieldNameUpper, "STATUS") && strings.Contains(descUpper, "状态") {
			log.Printf("根据表描述匹配：表=%s，描述=%s，匹配状态类字段", tm.TableRealName, tm.Description)
			return tm.TableRealName
		}
		if strings.Contains(fieldNameUpper, "STATE") && strings.Contains(descUpper, "状态") {
			log.Printf("根据表描述匹配：表=%s，描述=%s，匹配状态类字段", tm.TableRealName, tm.Description)
			return tm.TableRealName
		}

		// 地区类
		if (strings.Contains(fieldNameUpper, "DISTRICT") ||
			strings.Contains(fieldNameUpper, "REGION") ||
			strings.Contains(fieldNameUpper, "AREA") ||
			strings.Contains(fieldNameUpper, "DOM")) && strings.Contains(descUpper, "地区") {
			log.Printf("根据表描述匹配：表=%s，描述=%s，匹配地区类字段", tm.TableRealName, tm.Description)
			return tm.TableRealName
		}

		// 行业类
		if strings.Contains(fieldNameUpper, "INDUSTRY") && strings.Contains(descUpper, "行业") {
			log.Printf("根据表描述匹配：表=%s，描述=%s，匹配行业类字段", tm.TableRealName, tm.Description)
			return tm.TableRealName
		}

		// 如果表描述中包含用户输入的值，也认为是匹配的
		if strings.Contains(descUpper, nameValueUpper) {
			log.Printf("根据表描述匹配用户输入值：表=%s，描述=%s，值=%s", tm.TableRealName, tm.Description, nameValue)
			return tm.TableRealName
		}
	}

	// 2. 如果没有匹配到，尝试根据表名推断
	for _, tm := range tableMappings {
		tableNameUpper := strings.ToUpper(tm.TableRealName)

		// 状态类
		if strings.Contains(fieldNameUpper, "STATUS") &&
			(strings.Contains(tableNameUpper, "STATUS") || strings.Contains(tableNameUpper, "STATE")) {
			log.Printf("根据表名匹配：表=%s，匹配状态类字段", tm.TableRealName)
			return tm.TableRealName
		}

		// 地区类
		if (strings.Contains(fieldNameUpper, "DISTRICT") ||
			strings.Contains(fieldNameUpper, "REGION") ||
			strings.Contains(fieldNameUpper, "AREA") ||
			strings.Contains(fieldNameUpper, "DOM")) &&
			(strings.Contains(tableNameUpper, "REGION") ||
				strings.Contains(tableNameUpper, "DISTRICT") ||
				strings.Contains(tableNameUpper, "AREA") ||
				strings.Contains(tableNameUpper, "DOM")) {
			log.Printf("根据表名匹配：表=%s，匹配地区类字段", tm.TableRealName)
			return tm.TableRealName
		}

		// 行业类
		if strings.Contains(fieldNameUpper, "INDUSTRY") && strings.Contains(tableNameUpper, "INDUSTRY") {
			log.Printf("根据表名匹配：表=%s，匹配行业类字段", tm.TableRealName)
			return tm.TableRealName
		}
	}

	// 3. 如果还是没有匹配到，返回第一张表（如果有的话）
	if len(tableMappings) > 0 {
		log.Printf("未找到精确匹配，使用第一张表：表=%s", tableMappings[0].TableRealName)
		return tableMappings[0].TableRealName
	}

	// 4. 最后使用旧的推断逻辑作为兜底
	return s.guessCodeTableName(fieldName)
}

// guessCodeTableName 根据字段名推断码表名（兜底逻辑）
func (s *codeTableService) guessCodeTableName(fieldName string) string {
	fieldNameUpper := strings.ToUpper(fieldName)

	// 地区码表
	if strings.Contains(fieldNameUpper, "DISTRICT") ||
		strings.Contains(fieldNameUpper, "REGION") ||
		strings.Contains(fieldNameUpper, "AREA") ||
		strings.Contains(fieldNameUpper, "DOM") {
		return "region_code"
	}

	// 状态码表
	if strings.Contains(fieldNameUpper, "STATUS") ||
		strings.Contains(fieldNameUpper, "STATE") {
		return "status_code"
	}

	// 行业码表
	if strings.Contains(fieldNameUpper, "INDUSTRY") {
		return "industry_code"
	}

	// 默认返回字段名作为表名
	return strings.ToLower(fieldName)
}
