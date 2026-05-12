package services

import (
	"data-sampling-tool/models"
	"data-sampling-tool/repositories"
	"data-sampling-tool/utils"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// SamplingService 抽样任务服务接口
type SamplingService interface {
	CreateTask(request *models.SamplingRequest) (*models.SamplingTask, error)
	ExecuteTask(taskID uint) (*models.SamplingTask, error)
	ReExecuteTask(taskID uint, customSQL string) (*models.SamplingTask, error)
	GetTaskByID(id uint) (*models.SamplingTask, error)
	GetAllTasks() ([]models.SamplingTask, error)
	DeleteTask(id uint) error
	ExportExcel(taskID uint) ([]byte, error)
}

// samplingService 抽样任务服务实现
type samplingService struct {
	samplingRepo      repositories.SamplingRepository
	tableSourceRepo   repositories.TableSourceRepository
	dataSourceRepo    repositories.DataSourceRepository
	dataSourceService DataSourceService
}

// NewSamplingService 创建抽样任务服务实例
func NewSamplingService() SamplingService {
	return &samplingService{
		samplingRepo:      repositories.NewSamplingRepository(),
		tableSourceRepo:   repositories.NewTableSourceRepository(),
		dataSourceRepo:    repositories.NewDataSourceRepository(),
		dataSourceService: NewDataSourceService(),
	}
}

// CreateTask 创建抽样任务
func (s *samplingService) CreateTask(request *models.SamplingRequest) (*models.SamplingTask, error) {
	log.Printf("========== 创建抽样任务 ==========")
	log.Printf("请求参数: Name=%s, SampleCount=%d, TableSources数量=%d, CustomSQL长度=%d",
		request.Name, request.SampleCount, len(request.TableSources), len(request.CustomSQL))

	// 序列化筛选条件
	var filtersJSON []byte
	if request.Filters != nil && len(request.Filters) > 0 {
		var err error
		filtersJSON, err = json.Marshal(request.Filters)
		if err != nil {
			return nil, fmt.Errorf("序列化筛选条件失败: %v", err)
		}
	}

	// 创建任务
	task := &models.SamplingTask{
		Name:        request.Name,
		Description: request.Description,
		SampleCount: request.SampleCount,
		Filters:     string(filtersJSON),
		CustomSQL:   request.CustomSQL,
		Strategy:    request.Strategy,
		Status:      "pending",
	}

	err := s.samplingRepo.Create(task)
	if err != nil {
		return nil, fmt.Errorf("创建任务失败: %v", err)
	}

	log.Printf("任务创建成功, ID=%d", task.ID)

	// 创建表数据源配置（智能解析模式下可以为空）
	if request.CustomSQL != "" {
		log.Printf("智能解析模式：使用自定义SQL，table_sources可以为空")
	}
	for i, tableSourceReq := range request.TableSources {
		log.Printf("处理第%d个表数据源: DataSourceID=%d, TableName=%s, JoinType=%s, JoinOn=%s",
			i+1, tableSourceReq.DataSourceID, tableSourceReq.TableName, tableSourceReq.JoinType, tableSourceReq.JoinOn)

		// 验证数据源是否存在
		_, err := s.dataSourceRepo.FindByID(tableSourceReq.DataSourceID)
		if err != nil {
			return nil, fmt.Errorf("数据源不存在: %v", err)
		}

		tableSource := &models.TableSource{
			TaskID:       task.ID,
			DataSourceID: tableSourceReq.DataSourceID,
			TableName:    tableSourceReq.TableName,
			JoinType:     tableSourceReq.JoinType,
			JoinOn:       tableSourceReq.JoinOn,
		}

		err = s.tableSourceRepo.Create(tableSource)
		if err != nil {
			return nil, fmt.Errorf("创建表数据源失败: %v", err)
		}
		log.Printf("表数据源创建成功, ID=%d", tableSource.ID)
	}

	return task, nil
}

// ExecuteTask 执行抽样任务
func (s *samplingService) ExecuteTask(taskID uint) (*models.SamplingTask, error) {
	task, err := s.samplingRepo.GetByID(taskID)
	if err != nil {
		return nil, fmt.Errorf("任务不存在: %v", err)
	}

	tableSources, err := s.tableSourceRepo.GetByTaskID(taskID)
	if err != nil {
		return nil, fmt.Errorf("获取表数据源失败: %v", err)
	}

	// 智能解析模式：有custom_sql时不需要table_sources
	if len(tableSources) == 0 && task.CustomSQL == "" {
		return nil, fmt.Errorf("没有配置表数据源")
	}

	var filters []models.FilterCondition
	if task.Filters != "" {
		err = json.Unmarshal([]byte(task.Filters), &filters)
		if err != nil {
			return nil, fmt.Errorf("解析筛选条件失败: %v", err)
		}
	}

	var dataSource *models.DataSource
	if len(tableSources) > 0 {
		dataSource, err = s.dataSourceRepo.FindByID(tableSources[0].DataSourceID)
		if err != nil {
			return nil, fmt.Errorf("数据源不存在: %v", err)
		}
	} else {
		dataSources, _, err := s.dataSourceRepo.FindAll(1, 1)
		if err != nil || len(dataSources) == 0 {
			return nil, fmt.Errorf("没有可用的数据源")
		}
		dataSource = &dataSources[0]
		log.Printf("智能解析模式：使用默认数据源 ID=%d", dataSource.ID)
	}

	err = utils.TestDatabaseConnection(dataSource)
	if err != nil {
		return nil, fmt.Errorf("数据库连接失败: %v", err)
	}

	db, err := utils.GetDatabaseConnection(dataSource)
	if err != nil {
		return nil, fmt.Errorf("获取数据库连接失败: %v", err)
	}
	defer db.Close()

	// 构建WHERE子句
	whereClause := ""
	if len(filters) > 0 {
		whereClause, err = s.buildWhereClause(filters)
		if err != nil {
			return nil, fmt.Errorf("构建WHERE子句失败: %v", err)
		}
	}

	var data []map[string]interface{}

	// 当有custom_sql时，直接执行，不需要tableSources
	if task.CustomSQL != "" {
		log.Printf("使用自定义SQL: %s", task.CustomSQL)
		data, err = s.executeSampling(db, task.CustomSQL)
		if err != nil {
			return nil, fmt.Errorf("执行抽样失败: %v", err)
		}
	} else {
		// 根据策略选择抽样方式
		strategy := s.resolveStrategy(task.Strategy, db, tableSources[0].TableName, task.SampleCount)
		log.Printf("========== 执行抽样任务 ==========")
		log.Printf("任务ID: %d, 策略: %s, 抽样数量: %d", taskID, strategy, task.SampleCount)

		data, err = s.executeByStrategy(strategy, db, tableSources, filters, whereClause, task.SampleCount)
		if err != nil {
			return nil, fmt.Errorf("执行抽样失败: %v", err)
		}
	}

	task.Status = "completed"
	resultJSON, _ := json.Marshal(data)
	task.Result = string(resultJSON)
	err = s.samplingRepo.Update(task)
	if err != nil {
		return nil, fmt.Errorf("更新任务状态失败: %v", err)
	}

	return task, nil
}

// resolveStrategy 解析实际使用的抽样策略
func (s *samplingService) resolveStrategy(strategy string, db *sql.DB, tableName string, sampleCount int) models.SamplingStrategy {
	switch models.SamplingStrategy(strategy) {
	case models.StrategyOffset, models.StrategyPrimaryKey, models.StrategyRandomID:
		log.Printf("用户指定策略: %s", strategy)
		return models.SamplingStrategy(strategy)
	case models.StrategyAuto, "":
		selected := s.selectStrategy(db, tableName, sampleCount)
		log.Printf("自动选择策略: %s", selected)
		return selected
	default:
		log.Printf("未知策略'%s'，使用auto", strategy)
		return s.selectStrategy(db, tableName, sampleCount)
	}
}

// executeByStrategy 根据策略执行抽样
func (s *samplingService) executeByStrategy(strategy models.SamplingStrategy, db *sql.DB, tableSources []models.TableSource, filters []models.FilterCondition, whereClause string, sampleCount int) ([]map[string]interface{}, error) {
	mainTable := tableSources[0].TableName

	switch strategy {
	case models.StrategyPrimaryKey:
		if len(tableSources) > 1 {
			return s.executePrimaryKeySamplingWithJoin(db, tableSources, filters, sampleCount)
		}
		return s.executePrimaryKeySampling(db, mainTable, whereClause, sampleCount)

	case models.StrategyRandomID:
		if len(tableSources) > 1 {
			return s.executePrimaryKeySamplingWithJoin(db, tableSources, filters, sampleCount)
		}
		return s.executeRandomIDSampling(db, mainTable, whereClause, sampleCount)

	case models.StrategyOffset:
		fallthrough
	default:
		totalCount, err := s.getTableCount(db, mainTable, whereClause)
		if err != nil {
			return nil, fmt.Errorf("查询数据量失败: %v", err)
		}
		offset := s.generateRandomOffset(totalCount, sampleCount)
		sql, err := s.buildMultiTableSamplingSQL(tableSources, filters, sampleCount, offset)
		if err != nil {
			return nil, fmt.Errorf("构建SQL失败: %v", err)
		}
		return s.executeSampling(db, sql)
	}
}

// GetTaskByID 根据ID获取抽样任务
func (s *samplingService) GetTaskByID(id uint) (*models.SamplingTask, error) {
	return s.samplingRepo.GetByID(id)
}

// GetAllTasks 获取所有抽样任务
func (s *samplingService) GetAllTasks() ([]models.SamplingTask, error) {
	return s.samplingRepo.GetAll()
}

// DeleteTask 删除抽样任务
func (s *samplingService) DeleteTask(id uint) error {
	// 删除任务
	err := s.samplingRepo.Delete(id)
	if err != nil {
		return err
	}

	// 删除关联的表数据源
	err = s.tableSourceRepo.DeleteByTaskID(id)
	if err != nil {
		return err
	}

	return nil
}

// ReExecuteTask 重新执行抽样任务
func (s *samplingService) ReExecuteTask(taskID uint, customSQL string) (*models.SamplingTask, error) {
	log.Printf("========== 重新执行抽样任务 ==========")
	log.Printf("任务ID: %d, 新SQL长度: %d", taskID, len(customSQL))

	// 1. 根据taskID获取任务
	task, err := s.samplingRepo.GetByID(taskID)
	if err != nil {
		log.Printf("获取任务失败: %v", err)
		return nil, fmt.Errorf("任务不存在: %v", err)
	}

	// 2. 验证任务状态为 "completed" 或 "failed"
	if task.Status != "completed" && task.Status != "failed" {
		log.Printf("任务状态验证失败: 当前状态=%s, 期望状态=completed或failed", task.Status)
		return nil, fmt.Errorf("任务状态不正确，只能重新执行已完成或失败的任务，当前状态: %s", task.Status)
	}
	log.Printf("任务状态验证通过: %s", task.Status)

	// 3. 更新任务的 CustomSQL 字段
	task.CustomSQL = customSQL
	log.Printf("更新CustomSQL: %s", customSQL)

	// 4. 重置任务状态为 "pending"
	task.Status = "pending"
	log.Printf("重置任务状态为: pending")

	// 5. 清空旧的 Result 字段
	task.Result = ""
	log.Printf("清空旧的Result字段")

	// 6. 更新 UpdatedAt 时间
	task.UpdatedAt = time.Now()
	log.Printf("更新UpdatedAt时间: %v", task.UpdatedAt)

	// 7. 保存到数据库
	err = s.samplingRepo.Update(task)
	if err != nil {
		log.Printf("更新任务失败: %v", err)
		return nil, fmt.Errorf("更新任务失败: %v", err)
	}
	log.Printf("任务更新成功")

	// 8. 调用 ExecuteTask 执行任务
	log.Printf("开始执行任务...")
	result, err := s.ExecuteTask(taskID)
	if err != nil {
		log.Printf("执行任务失败: %v", err)
		return nil, fmt.Errorf("执行任务失败: %v", err)
	}

	log.Printf("任务重新执行成功")
	return result, nil
}

// ExportExcel 导出Excel文件
func (s *samplingService) ExportExcel(taskID uint) ([]byte, error) {
	// 获取任务信息
	task, err := s.samplingRepo.GetByID(taskID)
	if err != nil {
		return nil, fmt.Errorf("任务不存在: %v", err)
	}

	// 验证任务状态
	if task.Status != "completed" {
		return nil, fmt.Errorf("任务尚未完成，无法导出")
	}

	// 解析抽样结果
	var data []map[string]interface{}
	err = json.Unmarshal([]byte(task.Result), &data)
	if err != nil {
		return nil, fmt.Errorf("解析抽样结果失败: %v", err)
	}

	// 创建Excel文件
	f := excelize.NewFile()
	sheetName := "抽样结果"

	// 重命名默认的Sheet1为"抽样结果"，避免出现空白sheet
	err = f.SetSheetName("Sheet1", sheetName)
	if err != nil {
		return nil, fmt.Errorf("重命名工作表失败: %v", err)
	}

	// 写入表头和数据
	if len(data) > 0 {
		// 获取表头字段
		headers := make([]string, 0)
		for key := range data[0] {
			headers = append(headers, key)
		}

		// 写入表头
		for i, header := range headers {
			cell := fmt.Sprintf("%c1", 'A'+i)
			f.SetCellValue(sheetName, cell, header)
		}

		// 写入数据
		for rowIndex, rowData := range data {
			for colIndex, header := range headers {
				cell := fmt.Sprintf("%c%d", 'A'+colIndex, rowIndex+2)
				value := rowData[header]

				// 处理不同类型的值
				if value == nil {
					f.SetCellValue(sheetName, cell, "")
				} else {
					f.SetCellValue(sheetName, cell, value)
				}
			}
		}
	}

	// 保存为字节数组
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("保存Excel文件失败: %v", err)
	}

	return buf.Bytes(), nil
}

// validateFilters 验证筛选条件中的字段是否存在
func (s *samplingService) validateFilters(tableSources []models.TableSource, filters []models.FilterCondition) error {
	if len(filters) == 0 {
		return nil
	}

	// 获取所有表的字段信息
	tableFields := make(map[string][]string)

	for _, ts := range tableSources {
		// 获取数据源
		ds, err := s.dataSourceRepo.FindByID(ts.DataSourceID)
		if err != nil {
			continue
		}

		// 获取表字段
		fields, err := s.dataSourceService.GetFields(ds, ts.TableName)
		if err != nil {
			continue
		}

		fieldNames := make([]string, 0, len(fields))
		for _, f := range fields {
			fieldNames = append(fieldNames, f.FieldName)
		}
		tableFields[ts.TableName] = fieldNames
	}

	// 验证每个筛选条件的字段
	var invalidFields []string
	for _, filter := range filters {
		found := false
		for _, fields := range tableFields {
			for _, field := range fields {
				if strings.EqualFold(field, filter.Field) {
					found = true
					break
				}
			}
			if found {
				break
			}
		}

		if !found {
			invalidFields = append(invalidFields, filter.Field)
		}
	}

	if len(invalidFields) > 0 {
		// 构建错误信息
		var sb strings.Builder
		sb.WriteString("以下字段在表中不存在：\n")
		for _, field := range invalidFields {
			sb.WriteString(fmt.Sprintf("  - %s\n", field))
		}

		sb.WriteString("\n可用的字段：\n")
		for table, fields := range tableFields {
			sb.WriteString(fmt.Sprintf("表 %s:\n", table))
			for _, field := range fields {
				sb.WriteString(fmt.Sprintf("  - %s\n", field))
			}
		}

		return fmt.Errorf(sb.String())
	}

	return nil
}

// buildMultiTableSamplingSQL 构建多表联合抽样SQL
func (s *samplingService) buildMultiTableSamplingSQL(tableSources []models.TableSource, filters []models.FilterCondition, sampleCount int, offset int) (string, error) {
	if len(tableSources) == 0 {
		return "", fmt.Errorf("没有配置表数据源")
	}

	// 验证表名
	for i, ts := range tableSources {
		if strings.TrimSpace(ts.TableName) == "" {
			return "", fmt.Errorf("第%d个表的表名为空", i+1)
		}
		log.Printf("表%d: 名称=%s, JoinType=%s, JoinOn=%s", i+1, ts.TableName, ts.JoinType, ts.JoinOn)
	}

	// 验证单表查询时主表不应该有JOIN类型
	if len(tableSources) == 1 && strings.TrimSpace(tableSources[0].JoinType) != "" {
		log.Printf("警告：单表查询时主表不应该有JOIN类型，已忽略")
	}

	// 验证多表查询时后续表必须有完整的JOIN信息
	if len(tableSources) > 1 {
		for i := 1; i < len(tableSources); i++ {
			if strings.TrimSpace(tableSources[i].JoinType) == "" {
				return "", fmt.Errorf("第%d个表（非主表）的JOIN类型为空", i+1)
			}
			if strings.TrimSpace(tableSources[i].JoinOn) == "" {
				return "", fmt.Errorf("第%d个表（非主表）的JOIN条件为空", i+1)
			}
		}
	}

	// 获取第一个表作为主表
	mainTable := tableSources[0].TableName
	log.Printf("主表: %s", mainTable)

	// 为每个表生成别名
	tableAliases := make(map[string]string)
	for i, ts := range tableSources {
		alias := fmt.Sprintf("t%d", i+1)
		tableAliases[ts.TableName] = alias
		log.Printf("表 %s 使用别名: %s", ts.TableName, alias)
	}

	// 构建SELECT子句（使用别名）
	var selectFields []string
	for _, ts := range tableSources {
		alias := tableAliases[ts.TableName]
		selectFields = append(selectFields, fmt.Sprintf("%s.*", alias))
	}
	selectClause := strings.Join(selectFields, ", ")
	log.Printf("SELECT子句: %s", selectClause)

	// 构建FROM子句（使用别名）
	mainAlias := tableAliases[mainTable]
	fromClause := fmt.Sprintf("`%s` AS %s", mainTable, mainAlias)
	log.Printf("FROM子句: %s", fromClause)

	// 构建JOIN子句（使用别名）
	for i, ts := range tableSources {
		if i == 0 {
			continue // 跳过主表
		}

		alias := tableAliases[ts.TableName]
		joinClause := ""
		switch strings.ToUpper(ts.JoinType) {
		case "LEFT":
			joinClause = fmt.Sprintf("LEFT JOIN `%s` AS %s ON %s", ts.TableName, alias, ts.JoinOn)
		case "INNER":
			joinClause = fmt.Sprintf("INNER JOIN `%s` AS %s ON %s", ts.TableName, alias, ts.JoinOn)
		case "RIGHT":
			joinClause = fmt.Sprintf("RIGHT JOIN `%s` AS %s ON %s", ts.TableName, alias, ts.JoinOn)
		default:
			return "", fmt.Errorf("不支持的JOIN类型: %s", ts.JoinType)
		}

		log.Printf("JOIN子句%d: %s", i+1, joinClause)
		fromClause = fmt.Sprintf("%s %s", fromClause, joinClause)
	}

	// 构建WHERE子句（使用别名）
	whereClause := s.buildWhereClauseWithAlias(filters, tableAliases)
	log.Printf("WHERE子句: %s", (func() string {
		if whereClause == "" {
			return "(无WHERE条件)"
		}
		return whereClause
	}()))

	// 构建完整SQL
	sql := fmt.Sprintf("SELECT %s FROM %s", selectClause, fromClause)
	if whereClause != "" {
		sql = fmt.Sprintf("%s WHERE %s", sql, whereClause)
	}

	// 添加随机抽样和LIMIT（使用OFFSET方式，性能更优）
	sql = fmt.Sprintf("%s LIMIT %d OFFSET %d", sql, sampleCount, offset)

	// 验证SQL基本语法
	if strings.Contains(sql, "``") || strings.Contains(sql, "``") {
		return "", fmt.Errorf("SQL中存在空表名")
	}

	log.Printf("构建的SQL语句: %s", sql)
	return sql, nil
}

// buildWhereClause 构建WHERE子句
func (s *samplingService) buildWhereClause(filters []models.FilterCondition) (string, error) {
	if len(filters) == 0 {
		return "", nil
	}

	var conditions []string
	for _, filter := range filters {
		operator, err := s.getSQLOperator(filter.Operator)
		if err != nil {
			return "", err
		}

		// 判断字段名是否包含表名前缀（如 company_ar.DOM）
		// 如果包含，则不添加反引号，避免生成 `company_ar`.`DOM`
		fieldParts := strings.Split(filter.Field, ".")
		var field string
		if len(fieldParts) == 2 {
			// 字段名包含表名前缀，使用表名.字段名格式
			field = fmt.Sprintf("%s.%s", fieldParts[0], fieldParts[1])
		} else {
			// 普通字段名，添加反引号
			field = fmt.Sprintf("`%s`", filter.Field)
		}

		// trim防止LLM返回的operator包含前后空格导致分支判断失败
		upperOperator := strings.ToUpper(strings.TrimSpace(filter.Operator))
		if upperOperator == "BETWEEN" {
			condition := s.buildBetweenCondition(field, filter.Value)
			conditions = append(conditions, condition)
		} else if upperOperator == "IN" {
			condition := s.buildInCondition(field, filter.Value)
			conditions = append(conditions, condition)
		} else {
			value := s.sanitizeValue(filter.Value)
			condition := fmt.Sprintf("%s %s %s", field, operator, value)
			conditions = append(conditions, condition)
		}
	}

	return strings.Join(conditions, " AND "), nil
}

// buildInCondition 构建IN操作符的条件
func (s *samplingService) buildInCondition(field string, value interface{}) string {
	var values []string

	switch v := value.(type) {
	case []interface{}:
		// 数组类型（LLM返回的标准格式）
		for _, item := range v {
			strVal := fmt.Sprintf("%v", item)
			escaped := strings.ReplaceAll(strVal, "'", "''")
			values = append(values, fmt.Sprintf("'%s'", escaped))
		}
	case []string:
		// 字符串数组
		for _, item := range v {
			escaped := strings.ReplaceAll(item, "'", "''")
			values = append(values, fmt.Sprintf("'%s'", escaped))
		}
	case string:
		// 兼容LLM返回逗号分隔字符串的情况
		trimmed := strings.TrimSpace(v)
		if strings.Contains(trimmed, ",") {
			// 按逗号分隔：日期值不含逗号，简单split即可
			parts := strings.Split(trimmed, ",")
			for _, part := range parts {
				p := strings.TrimSpace(part)
				escaped := strings.ReplaceAll(p, "'", "''")
				values = append(values, fmt.Sprintf("'%s'", escaped))
			}
		} else if trimmed != "" {
			escaped := strings.ReplaceAll(trimmed, "'", "''")
			values = append(values, fmt.Sprintf("'%s'", escaped))
		}
	default:
		// 其他类型转换为字符串
		strVal := fmt.Sprintf("%v", v)
		escaped := strings.ReplaceAll(strVal, "'", "''")
		values = append(values, fmt.Sprintf("'%s'", escaped))
	}

	if len(values) == 0 {
		return "1=0"
	}

	return fmt.Sprintf("%s IN (%s)", field, strings.Join(values, ", "))
}

// buildBetweenCondition 构建BETWEEN操作符的条件
func (s *samplingService) buildBetweenCondition(field string, value interface{}) string {
	var values []string

	switch v := value.(type) {
	case []interface{}:
		// 数组类型（LLM返回的标准格式）
		for _, item := range v {
			strVal := fmt.Sprintf("%v", item)
			escaped := strings.ReplaceAll(strVal, "'", "''")
			values = append(values, escaped)
		}
	case []string:
		for _, item := range v {
			escaped := strings.ReplaceAll(item, "'", "''")
			values = append(values, escaped)
		}
	case string:
		// 兼容旧格式：用 AND 或逗号分隔
		trimmed := strings.TrimSpace(v)
		if strings.Contains(trimmed, " AND ") {
			// 格式：'起始值 AND 结束值'
			parts := strings.Split(trimmed, " AND ")
			for _, part := range parts {
				p := strings.TrimSpace(part)
				escaped := strings.ReplaceAll(p, "'", "''")
				values = append(values, escaped)
			}
		} else if strings.Contains(trimmed, ",") {
			// 格式：'起始值,结束值'，按逗号分隔
			// 注意：日期时间值本身不含逗号，直接split是安全的
			parts := strings.Split(trimmed, ",")
			for _, part := range parts {
				p := strings.TrimSpace(part)
				escaped := strings.ReplaceAll(p, "'", "''")
				values = append(values, escaped)
			}
		} else if trimmed != "" {
			// 单个值：无法构成BETWEEN，直接添加作为唯一值
			escaped := strings.ReplaceAll(trimmed, "'", "''")
			values = append(values, escaped)
		}
	default:
		// 其他类型转换为字符串
		strVal := fmt.Sprintf("%v", v)
		escaped := strings.ReplaceAll(strVal, "'", "''")
		values = append(values, escaped)
	}

	if len(values) >= 2 {
		return fmt.Sprintf("%s BETWEEN '%s' AND '%s'", field, values[0], values[1])
	}

	// 降级：值不足两个时使用等号
	log.Printf("【警告】BETWEEN条件值不足两个(field=%s, value=%v)，降级为等号", field, value)
	return fmt.Sprintf("%s = '%s'", field, value)
}

// getSQLOperator 获取SQL操作符
func (s *samplingService) getSQLOperator(operator string) (string, error) {
	switch strings.ToUpper(operator) {
	case "=":
		return "=", nil
	case "!=":
		return "!=", nil
	case ">":
		return ">", nil
	case ">=":
		return ">=", nil
	case "<":
		return "<", nil
	case "<=":
		return "<=", nil
	case "LIKE":
		return "LIKE", nil
	case "NOT LIKE":
		return "NOT LIKE", nil
	case "BETWEEN":
		return "BETWEEN", nil
	case "IN":
		return "IN", nil
	default:
		return "", fmt.Errorf("不支持的操作符: %s", operator)
	}
}

// sanitizeValue 处理值，防止SQL注入
func (s *samplingService) sanitizeValue(value interface{}) string {
	log.Printf("【调试】sanitizeValue 接收到的值类型: %T, 值: %v", value, value)

	switch v := value.(type) {
	case string:
		// 转义单引号
		escaped := strings.ReplaceAll(v, "'", "''")
		return fmt.Sprintf("'%s'", escaped)
	case int, int64, float32, float64, bool:
		return fmt.Sprintf("%v", v)
	case []string:
		// 处理IN操作符的多个值（字符串数组）
		values := make([]string, len(v))
		for i, val := range v {
			escaped := strings.ReplaceAll(val, "'", "''")
			values[i] = fmt.Sprintf("'%s'", escaped)
		}
		return fmt.Sprintf("(%s)", strings.Join(values, ", "))
	case []interface{}:
		// 处理IN操作符的多个值（interface数组，LLM返回的格式）
		values := make([]string, len(v))
		for i, val := range v {
			// 将每个值转换为字符串并转义
			strVal := fmt.Sprintf("%v", val)
			escaped := strings.ReplaceAll(strVal, "'", "''")
			values[i] = fmt.Sprintf("'%s'", escaped)
		}
		return fmt.Sprintf("(%s)", strings.Join(values, ", "))
	default:
		// 其他类型转换为字符串
		log.Printf("【警告】sanitizeValue 遇到未知类型: %T, 使用默认处理", value)
		return fmt.Sprintf("'%v'", v)
	}
}

// executeSampling 执行抽样并返回结果
func (s *samplingService) executeSampling(db *sql.DB, sql string) ([]map[string]interface{}, error) {
	rows, err := db.Query(sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// 获取列信息
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	// 准备结果数据
	var results []map[string]interface{}

	// 遍历结果
	for rows.Next() {
		// 创建值的切片
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))

		for i := range columns {
			valuePtrs[i] = &values[i]
		}

		// 扫描行数据
		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}

		// 构建结果映射
		row := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]

			// 处理空值
			if val == nil {
				row[col] = nil
				continue
			}

			// 转换值类型
			switch v := val.(type) {
			case []byte:
				row[col] = string(v)
			case time.Time:
				row[col] = v.Format("2006-01-02 15:04:05")
			default:
				row[col] = v
			}
		}

		results = append(results, row)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

// getTableCount 获取表的总数据量
func (s *samplingService) getTableCount(db *sql.DB, tableName string, whereClause string) (int, error) {
	var count int
	var query string

	if whereClause != "" {
		query = fmt.Sprintf("SELECT COUNT(*) FROM `%s` WHERE %s", tableName, whereClause)
	} else {
		query = fmt.Sprintf("SELECT COUNT(*) FROM `%s`", tableName)
	}

	err := db.QueryRow(query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("查询表数据量失败: %v", err)
	}

	log.Printf("表 %s 的数据量: %d", tableName, count)
	return count, nil
}

// generateRandomOffset 生成随机偏移量
func (s *samplingService) generateRandomOffset(totalCount, sampleCount int) int {
	if totalCount <= sampleCount {
		return 0
	}

	maxOffset := totalCount - sampleCount
	offset := rand.Intn(maxOffset + 1)

	log.Printf("总数据量: %d, 采样数量: %d, 随机偏移量: %d", totalCount, sampleCount, offset)
	return offset
}

// buildWhereClauseWithAlias 构建带别名的WHERE子句
func (s *samplingService) buildWhereClauseWithAlias(filters []models.FilterCondition, tableAliases map[string]string) string {
	if len(filters) == 0 {
		return ""
	}

	var conditions []string
	for _, filter := range filters {
		operator, err := s.getSQLOperator(filter.Operator)
		if err != nil {
			continue
		}

		field := filter.Field
		fieldParts := strings.Split(filter.Field, ".")
		if len(fieldParts) == 2 {
			tableName := fieldParts[0]
			fieldName := fieldParts[1]
			if alias, ok := tableAliases[tableName]; ok {
				field = fmt.Sprintf("%s.%s", alias, fieldName)
			}
		} else {
			for _, alias := range tableAliases {
				field = fmt.Sprintf("%s.`%s`", alias, filter.Field)
				break
			}
		}

		// trim防止LLM返回的operator包含前后空格导致分支判断失败
		upperOperator := strings.ToUpper(strings.TrimSpace(filter.Operator))
		var condition string
		if upperOperator == "IN" {
			condition = s.buildInCondition(field, filter.Value)
		} else if upperOperator == "BETWEEN" {
			condition = s.buildBetweenCondition(field, filter.Value)
		} else {
			value := s.sanitizeValue(filter.Value)
			condition = fmt.Sprintf("%s %s %s", field, operator, value)
		}
		conditions = append(conditions, condition)
	}

	return strings.Join(conditions, " AND ")
}

// getPrimaryKeyRange 获取表的主键最小值和最大值（走索引，毫秒级）
func (s *samplingService) getPrimaryKeyRange(db *sql.DB, tableName string, whereClause string) (minID, maxID int64, err error) {
	var query string
	if whereClause != "" {
		query = fmt.Sprintf("SELECT MIN(id), MAX(id) FROM `%s` WHERE %s", tableName, whereClause)
	} else {
		query = fmt.Sprintf("SELECT MIN(id), MAX(id) FROM `%s`", tableName)
	}

	err = db.QueryRow(query).Scan(&minID, &maxID)
	if err != nil {
		return 0, 0, fmt.Errorf("获取主键范围失败: %v", err)
	}

	log.Printf("表 %s 主键范围: min=%d, max=%d", tableName, minID, maxID)
	return minID, maxID, nil
}

// estimateTableRowCount 快速估算表行数（使用SHOW TABLE STATUS，毫秒级）
func (s *samplingService) estimateTableRowCount(db *sql.DB, tableName string) (int64, error) {
	rows, err := db.Query(fmt.Sprintf("SHOW TABLE STATUS LIKE '%s'", tableName))
	if err != nil {
		return 0, fmt.Errorf("获取表状态失败: %v", err)
	}
	defer rows.Close()

	cols, _ := rows.Columns()
	colIdx := -1
	for i, col := range cols {
		if col == "Rows" {
			colIdx = i
			break
		}
	}
	if colIdx == -1 {
		return 0, fmt.Errorf("未找到Rows列")
	}

	if rows.Next() {
		values := make([]interface{}, len(cols))
		for i := range values {
			values[i] = new(interface{})
		}
		if err := rows.Scan(values...); err != nil {
			return 0, fmt.Errorf("扫描表状态失败: %v", err)
		}

		switch v := (*(values[colIdx].(*interface{}))).(type) {
		case int64:
			return v, nil
		case uint64:
			return int64(v), nil
		case []byte:
			var rowCount int64
			fmt.Sscanf(string(v), "%d", &rowCount)
			return rowCount, nil
		case string:
			var rowCount int64
			fmt.Sscanf(v, "%d", &rowCount)
			return rowCount, nil
		default:
			return 0, fmt.Errorf("无法解析行数: %v", v)
		}
	}

	return 0, fmt.Errorf("未获取到表状态")
}

// hasAutoIncrementPrimaryKey 检查表是否有自增主键
func (s *samplingService) hasAutoIncrementPrimaryKey(db *sql.DB, tableName string) (bool, string, error) {
	query := fmt.Sprintf("SHOW COLUMNS FROM `%s` WHERE `Key` = 'PRI'", tableName)
	rows, err := db.Query(query)
	if err != nil {
		return false, "", fmt.Errorf("查询主键失败: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var field, typ, null, key string
		var defaultVal, extra interface{}
		if err := rows.Scan(&field, &typ, &null, &key, &defaultVal, &extra); err != nil {
			continue
		}
		extraStr := fmt.Sprintf("%v", extra)
		if strings.Contains(strings.ToLower(extraStr), "auto_increment") {
			return true, field, nil
		}
		return true, field, nil
	}

	return false, "", nil
}

// selectStrategy 根据数据量和表特征自动选择抽样策略
func (s *samplingService) selectStrategy(db *sql.DB, tableName string, sampleCount int) models.SamplingStrategy {
	hasPK, pkField, err := s.hasAutoIncrementPrimaryKey(db, tableName)
	if err != nil {
		log.Printf("检查主键失败: %v，使用offset策略", err)
		return models.StrategyOffset
	}

	if !hasPK {
		log.Printf("表 %s 无自增主键，使用offset策略", tableName)
		return models.StrategyOffset
	}

	log.Printf("表 %s 有主键字段: %s", tableName, pkField)

	rowCount, err := s.estimateTableRowCount(db, tableName)
	if err != nil {
		log.Printf("估算行数失败: %v，使用primary_key策略", err)
		return models.StrategyPrimaryKey
	}

	log.Printf("表 %s 估算行数: %d", tableName, rowCount)

	// 根据数据量选择策略
	if rowCount < 5000000 {
		log.Printf("数据量<500万，使用offset策略")
		return models.StrategyOffset
	}

	log.Printf("数据量>=500万，使用primary_key策略")
	return models.StrategyPrimaryKey
}

// executePrimaryKeySampling 基于主键范围的随机抽样（亿级数据推荐）
func (s *samplingService) executePrimaryKeySampling(db *sql.DB, tableName string, whereClause string, sampleCount int) ([]map[string]interface{}, error) {
	log.Printf("========== 使用主键范围抽样策略 ==========")

	// 获取主键范围
	minID, maxID, err := s.getPrimaryKeyRange(db, tableName, whereClause)
	if err != nil {
		return nil, fmt.Errorf("获取主键范围失败: %v", err)
	}

	if minID >= maxID {
		log.Printf("主键范围为空或只有一条数据，使用offset策略")
		totalCount, err := s.getTableCount(db, tableName, whereClause)
		if err != nil {
			return nil, err
		}
		offset := s.generateRandomOffset(totalCount, sampleCount)
		sql := fmt.Sprintf("SELECT * FROM `%s`", tableName)
		if whereClause != "" {
			sql += " WHERE " + whereClause
		}
		sql += fmt.Sprintf(" LIMIT %d OFFSET %d", sampleCount, offset)
		return s.executeSampling(db, sql)
	}

	// 将主键范围分成sampleCount个段
	totalRange := maxID - minID
	segmentSize := totalRange / int64(sampleCount)
	if segmentSize == 0 {
		segmentSize = 1
	}

	log.Printf("主键范围: [%d, %d], 总范围: %d, 分段大小: %d, 分段数: %d",
		minID, maxID, totalRange, segmentSize, sampleCount)

	// 构建UNION ALL查询（每段随机取一条）
	var unionParts []string
	for i := 0; i < sampleCount; i++ {
		segStart := minID + int64(i)*segmentSize
		segEnd := segStart + segmentSize
		if i == sampleCount-1 {
			segEnd = maxID + 1
		}

		// 在段内随机选一个起始点
		randomOffset := rand.Int63n(segmentSize)
		randomStart := segStart + randomOffset
		if randomStart >= segEnd {
			randomStart = segEnd - 1
		}

		part := fmt.Sprintf("SELECT * FROM `%s` WHERE id >= %d", tableName, randomStart)
		if whereClause != "" {
			part += " AND " + whereClause
		}
		part += " LIMIT 1"
		unionParts = append(unionParts, part)
	}

	// 分批执行UNION ALL（MySQL对UNION ALL数量有限制，每批最多50个）
	var allResults []map[string]interface{}
	batchSize := 50

	for batchStart := 0; batchStart < len(unionParts); batchStart += batchSize {
		batchEnd := batchStart + batchSize
		if batchEnd > len(unionParts) {
			batchEnd = len(unionParts)
		}

		batchQuery := strings.Join(unionParts[batchStart:batchEnd], " UNION ALL ")
		log.Printf("执行第%d批UNION ALL查询: %d-%d", batchStart/batchSize+1, batchStart+1, batchEnd)

		results, err := s.executeSampling(db, batchQuery)
		if err != nil {
			log.Printf("批次查询失败: %v，跳过", err)
			continue
		}

		allResults = append(allResults, results...)
	}

	log.Printf("主键范围抽样完成: 获取 %d 条数据", len(allResults))

	// 如果结果不足，补充查询
	if len(allResults) < sampleCount {
		allResults = s.compensateForGaps(db, tableName, whereClause, allResults, sampleCount)
	}

	return allResults, nil
}

// executeRandomIDSampling 基于随机ID的抽样（亿级数据，ID连续性好时更高效）
func (s *samplingService) executeRandomIDSampling(db *sql.DB, tableName string, whereClause string, sampleCount int) ([]map[string]interface{}, error) {
	log.Printf("========== 使用随机ID抽样策略 ==========")

	minID, maxID, err := s.getPrimaryKeyRange(db, tableName, whereClause)
	if err != nil {
		return nil, fmt.Errorf("获取主键范围失败: %v", err)
	}

	if minID >= maxID {
		return s.executePrimaryKeySampling(db, tableName, whereClause, sampleCount)
	}

	// 生成随机ID列表
	randomIDs := make([]int64, 0, sampleCount*2)
	usedIDs := make(map[int64]bool)

	for len(randomIDs) < sampleCount*2 {
		randomID := minID + rand.Int63n(maxID-minID)
		if !usedIDs[randomID] {
			randomIDs = append(randomIDs, randomID)
			usedIDs[randomID] = true
		}
	}

	// 构建IN查询
	idStrs := make([]string, len(randomIDs))
	for i, id := range randomIDs {
		idStrs[i] = fmt.Sprintf("%d", id)
	}

	query := fmt.Sprintf("SELECT * FROM `%s` WHERE id IN (%s)", tableName, strings.Join(idStrs, ","))
	if whereClause != "" {
		query += " AND " + whereClause
	}
	query += fmt.Sprintf(" LIMIT %d", sampleCount)

	log.Printf("随机ID查询: 生成%d个随机ID, ID范围[%d, %d]", len(randomIDs), minID, maxID)

	results, err := s.executeSampling(db, query)
	if err != nil {
		return nil, fmt.Errorf("随机ID查询失败: %v", err)
	}

	log.Printf("随机ID抽样完成: 获取 %d 条数据", len(results))

	// 如果结果不足，用主键范围策略补充
	if len(results) < sampleCount {
		log.Printf("随机ID结果不足(%d<%d)，补充查询", len(results), sampleCount)
		results = s.compensateForGaps(db, tableName, whereClause, results, sampleCount)
	}

	return results, nil
}

// compensateForGaps 补偿ID不连续导致的数据不足
func (s *samplingService) compensateForGaps(db *sql.DB, tableName string, whereClause string, existingResults []map[string]interface{}, targetCount int) []map[string]interface{} {
	needed := targetCount - len(existingResults)
	if needed <= 0 {
		return existingResults
	}

	log.Printf("开始补偿查询: 还需 %d 条数据", needed)

	// 收集已获取的ID，避免重复
	existingIDs := make(map[int64]bool)
	for _, row := range existingResults {
		if id, ok := row["id"]; ok {
			switch v := id.(type) {
			case int64:
				existingIDs[v] = true
			case float64:
				existingIDs[int64(v)] = true
			case string:
				var idVal int64
				fmt.Sscanf(v, "%d", &idVal)
				existingIDs[idVal] = true
			}
		}
	}

	// 在已有ID附近进行小范围补充查询
	for _, row := range existingResults {
		if needed <= 0 {
			break
		}

		if id, ok := row["id"]; ok {
			var idVal int64
			switch v := id.(type) {
			case int64:
				idVal = v
			case float64:
				idVal = int64(v)
			case string:
				fmt.Sscanf(v, "%d", &idVal)
			default:
				continue
			}

			// 在ID附近±1000范围内补充查询
			compensateQuery := fmt.Sprintf(
				"SELECT * FROM `%s` WHERE id >= %d AND id <= %d AND id != %d",
				tableName, idVal-1000, idVal+1000, idVal)
			if whereClause != "" {
				compensateQuery += " AND " + whereClause
			}
			compensateQuery += fmt.Sprintf(" LIMIT %d", needed)

			compResults, err := s.executeSampling(db, compensateQuery)
			if err != nil {
				continue
			}

			for _, compRow := range compResults {
				if needed <= 0 {
					break
				}
				if compID, ok := compRow["id"]; ok {
					switch v := compID.(type) {
					case int64:
						if existingIDs[v] {
							continue
						}
						existingIDs[v] = true
					case float64:
						if existingIDs[int64(v)] {
							continue
						}
						existingIDs[int64(v)] = true
					}
				}
				existingResults = append(existingResults, compRow)
				needed--
			}
		}
	}

	// 如果仍然不足，使用OFFSET方式补充最后的数据
	if needed > 0 {
		log.Printf("补偿后仍不足，使用OFFSET补充剩余 %d 条", needed)
		excludeIDs := make([]string, 0, len(existingIDs))
		for id := range existingIDs {
			excludeIDs = append(excludeIDs, fmt.Sprintf("%d", id))
		}

		fallbackQuery := fmt.Sprintf("SELECT * FROM `%s`", tableName)
		if whereClause != "" {
			fallbackQuery += " WHERE " + whereClause
		}
		if len(excludeIDs) > 0 && len(excludeIDs) < 1000 {
			if whereClause != "" {
				fallbackQuery += " AND"
			} else {
				fallbackQuery += " WHERE"
			}
			fallbackQuery += fmt.Sprintf(" id NOT IN (%s)", strings.Join(excludeIDs, ","))
		}
		fallbackQuery += fmt.Sprintf(" LIMIT %d", needed)

		fallbackResults, err := s.executeSampling(db, fallbackQuery)
		if err == nil {
			existingResults = append(existingResults, fallbackResults...)
		}
	}

	log.Printf("补偿查询完成: 最终获取 %d 条数据", len(existingResults))
	return existingResults
}

// executePrimaryKeySamplingWithJoin 带JOIN的主键范围抽样
func (s *samplingService) executePrimaryKeySamplingWithJoin(db *sql.DB, tableSources []models.TableSource, filters []models.FilterCondition, sampleCount int) ([]map[string]interface{}, error) {
	log.Printf("========== 使用主键范围+JOIN抽样策略 ==========")

	mainTable := tableSources[0].TableName
	whereClauseForCount := ""
	if len(filters) > 0 {
		wc, err := s.buildWhereClause(filters)
		if err != nil {
			return nil, err
		}
		whereClauseForCount = wc
	}

	// 先对主表进行主键范围抽样，获取随机ID
	mainResults, err := s.executePrimaryKeySampling(db, mainTable, whereClauseForCount, sampleCount)
	if err != nil {
		return nil, fmt.Errorf("主表抽样失败: %v", err)
	}

	if len(mainResults) == 0 {
		return nil, fmt.Errorf("主表抽样结果为空")
	}

	// 收集主表的ID列表
	var mainIDs []string
	for _, row := range mainResults {
		if id, ok := row["id"]; ok {
			switch v := id.(type) {
			case int64:
				mainIDs = append(mainIDs, fmt.Sprintf("%d", v))
			case float64:
				mainIDs = append(mainIDs, fmt.Sprintf("%.0f", v))
			case string:
				mainIDs = append(mainIDs, v)
			}
		}
	}

	if len(mainIDs) == 0 {
		log.Printf("主表结果中无id字段，退回普通JOIN查询")
		offset := s.generateRandomOffset(len(mainResults), sampleCount)
		sql, err := s.buildMultiTableSamplingSQL(tableSources, filters, sampleCount, offset)
		if err != nil {
			return nil, err
		}
		return s.executeSampling(db, sql)
	}

	// 用主表ID列表进行JOIN查询
	tableAliases := make(map[string]string)
	for i, ts := range tableSources {
		tableAliases[ts.TableName] = fmt.Sprintf("t%d", i+1)
	}

	var selectFields []string
	for _, ts := range tableSources {
		selectFields = append(selectFields, fmt.Sprintf("%s.*", tableAliases[ts.TableName]))
	}

	mainAlias := tableAliases[mainTable]
	fromClause := fmt.Sprintf("`%s` AS %s", mainTable, mainAlias)

	for i, ts := range tableSources {
		if i == 0 {
			continue
		}
		alias := tableAliases[ts.TableName]
		joinOn := ts.JoinOn
		for tableName, aliasName := range tableAliases {
			joinOn = strings.ReplaceAll(joinOn, tableName+".", aliasName+".")
		}
		fromClause += fmt.Sprintf(" %s JOIN `%s` AS %s ON %s", strings.ToUpper(ts.JoinType), ts.TableName, alias, joinOn)
	}

	joinSQL := fmt.Sprintf("SELECT %s FROM %s WHERE %s.id IN (%s)",
		strings.Join(selectFields, ", "), fromClause, mainAlias, strings.Join(mainIDs, ","))

	// 添加额外的WHERE条件
	whereClauseWithAlias := s.buildWhereClauseWithAlias(filters, tableAliases)
	if whereClauseWithAlias != "" {
		joinSQL += " AND " + whereClauseWithAlias
	}

	log.Printf("JOIN抽样SQL: %s", joinSQL)

	return s.executeSampling(db, joinSQL)
}
