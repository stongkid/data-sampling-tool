package services

import (
	"context"
	"data-sampling-tool/models"
	"data-sampling-tool/repositories"
	"data-sampling-tool/services/llm"
	"encoding/json"
	"fmt"
	"log"
	"strings"
)

// LLMService LLM服务接口
type LLMService interface {
	GetAllConfigs() ([]models.LLMConfig, error)
	GetConfigByID(id uint) (*models.LLMConfig, error)
	CreateConfig(request *models.LLMConfigRequest) (*models.LLMConfig, error)
	UpdateConfig(id uint, request *models.LLMConfigRequest) (*models.LLMConfig, error)
	DeleteConfig(id uint) error
	TestConfig(id uint) error
	GetProviderInfo() []models.LLMProviderInfo
	SmartParse(ctx context.Context, request *models.SmartParseRequest) (*models.SmartParseResult, error)
}

// llmService LLM服务实现
type llmService struct {
	configRepo       repositories.LLMConfigRepository
	dataSourceRepo   repositories.DataSourceRepository
	tableMappingRepo repositories.TableMappingRepository
	fieldMappingRepo repositories.FieldMappingRepository
	codeTableService CodeTableService
	providers        map[string]llm.Provider
}

// NewLLMService 创建LLM服务实例
func NewLLMService() LLMService {
	providers := make(map[string]llm.Provider)
	providers["deepseek"] = llm.NewDeepSeekProvider()
	providers["zhipu"] = llm.NewZhipuProvider()

	return &llmService{
		configRepo:       repositories.NewLLMConfigRepository(),
		dataSourceRepo:   repositories.NewDataSourceRepository(),
		tableMappingRepo: repositories.NewTableMappingRepository(),
		fieldMappingRepo: repositories.NewFieldMappingRepository(),
		codeTableService: NewCodeTableService(),
		providers:        providers,
	}
}

// getProvider 根据提供商名称获取Provider实例
func (s *llmService) getProvider(providerName string) llm.Provider {
	return s.providers[providerName]
}

// GetAllConfigs 获取所有LLM配置
func (s *llmService) GetAllConfigs() ([]models.LLMConfig, error) {
	return s.configRepo.GetAll()
}

// GetConfigByID 根据ID获取LLM配置
func (s *llmService) GetConfigByID(id uint) (*models.LLMConfig, error) {
	return s.configRepo.GetByID(id)
}

// CreateConfig 创建LLM配置
func (s *llmService) CreateConfig(request *models.LLMConfigRequest) (*models.LLMConfig, error) {
	config := &models.LLMConfig{
		Name:        request.Name,
		Provider:    request.Provider,
		APIKey:      request.APIKey,
		APIEndpoint: request.APIEndpoint,
		ModelName:   request.ModelName,
		Temperature: request.Temperature,
		MaxTokens:   request.MaxTokens,
	}

	if request.IsActive != nil {
		config.IsActive = *request.IsActive
	} else {
		config.IsActive = true
	}

	if config.Temperature == 0 {
		config.Temperature = 0.7
	}
	if config.MaxTokens == 0 {
		config.MaxTokens = 4096
	}

	err := s.configRepo.Create(config)
	if err != nil {
		return nil, err
	}

	return config, nil
}

// UpdateConfig 更新LLM配置
func (s *llmService) UpdateConfig(id uint, request *models.LLMConfigRequest) (*models.LLMConfig, error) {
	config, err := s.configRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	config.Name = request.Name
	config.Provider = request.Provider
	config.ModelName = request.ModelName
	config.Temperature = request.Temperature
	config.MaxTokens = request.MaxTokens

	if request.APIKey != "" {
		config.APIKey = request.APIKey
	}
	if request.APIEndpoint != "" {
		config.APIEndpoint = request.APIEndpoint
	}
	if request.IsActive != nil {
		config.IsActive = *request.IsActive
	}

	err = s.configRepo.Update(config)
	if err != nil {
		return nil, err
	}

	return config, nil
}

// DeleteConfig 删除LLM配置
func (s *llmService) DeleteConfig(id uint) error {
	return s.configRepo.Delete(id)
}

// TestConfig 测试LLM配置连接
func (s *llmService) TestConfig(id uint) error {
	config, err := s.configRepo.GetByID(id)
	if err != nil {
		return err
	}

	provider := s.getProvider(config.Provider)
	if provider == nil {
		return fmt.Errorf("不支持的提供商: %s", config.Provider)
	}

	ctx := context.Background()
	chatRequest := &llm.ChatRequest{
		Model: config.ModelName,
		Messages: []llm.ChatMessage{
			{Role: "user", Content: "Hello"},
		},
		MaxTokens: 10,
	}

	endpoint := config.APIEndpoint
	if endpoint == "" {
		endpoint = provider.GetDefaultEndpoint()
	}

	_, err = provider.Chat(ctx, config.APIKey, endpoint, chatRequest)
	return err
}

// GetProviderInfo 获取提供商信息
func (s *llmService) GetProviderInfo() []models.LLMProviderInfo {
	return models.GetProviderInfo()
}

// ==================== 辅助方法 ====================

// getTablesByDataSourceID 获取数据源下的所有表（包含关键字段信息和全部字段摘要）
func (s *llmService) getTablesByDataSourceID(dataSourceID uint) ([]models.TableInfoForMatch, error) {
	tableMappings, err := s.tableMappingRepo.FindByDataSourceID(dataSourceID)
	if err != nil {
		log.Printf("获取数据源下的表失败: %v", err)
		return nil, fmt.Errorf("获取数据源下的表失败: %v", err)
	}

	var tables []models.TableInfoForMatch
	for _, tm := range tableMappings {
		// 获取该表的关键字段（主键、标记为关键的字段）
		keyFields, err := s.getKeyFieldsByTableMappingID(tm.ID)
		if err != nil {
			log.Printf("获取表 %s 的关键字段失败: %v", tm.TableRealName, err)
		}

		// 获取该表的所有字段（含注释，帮助LLM选表时判断字段归属）
		allFields, err := s.getAllFieldsByTableMappingID(tm.ID)
		if err != nil {
			log.Printf("获取表 %s 的全部字段失败: %v", tm.TableRealName, err)
		}

		tables = append(tables, models.TableInfoForMatch{
			TableName:   tm.TableRealName,
			Description: tm.Description,
			KeyFields:   keyFields,
			AllFields:   allFields,
		})
	}

	log.Printf("数据源ID=%d 下共有 %d 张表", dataSourceID, len(tables))
	return tables, nil
}

// getKeyFieldsByTableMappingID 获取表的关键字段（主键、标记为关键的字段）
func (s *llmService) getKeyFieldsByTableMappingID(tableMappingID uint) ([]models.KeyFieldInfo, error) {
	fieldMappings, err := s.fieldMappingRepo.FindByTableMappingID(tableMappingID)
	if err != nil {
		return nil, err
	}

	var keyFields []models.KeyFieldInfo
	for _, fm := range fieldMappings {
		// 只获取关键字段（主键或标记为关键的字段）
		if fm.IsKeyField {
			keyFields = append(keyFields, models.KeyFieldInfo{
				FieldName: fm.FieldName,
				FieldType: fm.FieldType,
				IsPrimary: fm.IsKeyField,
				Comment:   fm.Description,
			})
		}
	}

	// 如果没有标记的关键字段，取前5个字段作为参考
	if len(keyFields) == 0 && len(fieldMappings) > 0 {
		limit := 5
		if len(fieldMappings) < limit {
			limit = len(fieldMappings)
		}
		for i := 0; i < limit; i++ {
			fm := fieldMappings[i]
			keyFields = append(keyFields, models.KeyFieldInfo{
				FieldName: fm.FieldName,
				FieldType: fm.FieldType,
				IsPrimary: fm.IsKeyField,
				Comment:   fm.Description,
			})
		}
	}

	return keyFields, nil
}

// getAllFieldsByTableMappingID 获取表的所有字段信息（含注释，用于第二层表匹配Prompt）
func (s *llmService) getAllFieldsByTableMappingID(tableMappingID uint) ([]models.FieldInfoForMatch, error) {
	fieldMappings, err := s.fieldMappingRepo.FindByTableMappingID(tableMappingID)
	if err != nil {
		return nil, err
	}

	var fields []models.FieldInfoForMatch
	for _, fm := range fieldMappings {
		fields = append(fields, models.FieldInfoForMatch{
			FieldName: fm.FieldName,
			FieldType: fm.FieldType,
			Comment:   fm.Description,
		})
	}

	return fields, nil
}

// getFieldsByTableName 根据表名获取字段信息
func (s *llmService) getFieldsByTableName(tableName string) ([]models.FieldInfoForMatch, error) {
	tableMappings, _, err := s.tableMappingRepo.FindAll(1, 1000)
	if err != nil {
		log.Printf("获取表映射列表失败: %v", err)
		return nil, fmt.Errorf("获取表映射列表失败: %v", err)
	}

	var tableMappingID uint
	var found bool
	for _, tm := range tableMappings {
		if tm.TableRealName == tableName {
			tableMappingID = tm.ID
			found = true
			break
		}
	}

	if !found {
		log.Printf("表不存在: %s", tableName)
		return nil, fmt.Errorf("表不存在: %s", tableName)
	}

	fieldMappings, err := s.fieldMappingRepo.FindByTableMappingID(tableMappingID)
	if err != nil {
		log.Printf("获取字段映射失败: %v", err)
		return nil, fmt.Errorf("获取字段映射失败: %v", err)
	}

	var fields []models.FieldInfoForMatch
	for _, fm := range fieldMappings {
		fields = append(fields, models.FieldInfoForMatch{
			FieldName: fm.FieldName,
			FieldType: fm.FieldType,
			Comment:   fm.Description,
		})
	}

	log.Printf("表 %s 共有 %d 个字段", tableName, len(fields))
	return fields, nil
}

// extractJSON 从LLM响应中提取JSON内容
func (s *llmService) extractJSON(content string) string {
	jsonStr := strings.TrimSpace(content)

	// 处理 ```json 格式
	if strings.Contains(content, "```json") {
		start := strings.Index(content, "```json") + 7
		// 跳过 ```json 后面的换行符和空白
		for start < len(content) && (content[start] == '\n' || content[start] == '\r' || content[start] == ' ') {
			start++
		}
		// 找到结束的 ```
		remaining := content[start:]
		end := strings.Index(remaining, "```")
		if end > 0 {
			jsonStr = strings.TrimSpace(remaining[:end])
		} else {
			// 没有找到结束标记，取剩余部分
			jsonStr = strings.TrimSpace(remaining)
		}
	} else if strings.Contains(content, "```") {
		// 处理普通 ``` 格式
		start := strings.Index(content, "```") + 3
		// 跳过可能的语言标识符（如json）和换行符
		for start < len(content) && content[start] != '\n' && content[start] != '{' && content[start] != '[' {
			start++
		}
		// 如果停在换行符上，再跳过换行符
		if start < len(content) && content[start] == '\n' {
			start++
		}
		remaining := content[start:]
		end := strings.Index(remaining, "```")
		if end > 0 {
			jsonStr = strings.TrimSpace(remaining[:end])
		} else {
			jsonStr = strings.TrimSpace(remaining)
		}
	}

	// 如果提取的内容为空，返回原始内容
	if jsonStr == "" {
		return content
	}

	return jsonStr
}

// ==================== Prompt构建方法 ====================

// buildDataSourceMatchPrompt 构建数据源匹配Prompt（第一层）
func (s *llmService) buildDataSourceMatchPrompt(dataSources []models.DataSource, query string) string {
	var sb strings.Builder

	sb.WriteString("你是一个数据源选择专家。请根据用户的查询意图，精确选择最相关的数据源。\n\n")
	sb.WriteString("【重要原则】\n")
	sb.WriteString("1. 只选择与查询意图直接相关的数据源，排除无关数据源\n")
	sb.WriteString("2. 如果查询企业基本信息，选择包含企业基础信息的数据源，排除经营风险、财务风险等专题数据源\n")
	sb.WriteString("3. 如果查询涉及多个主题，可以选择多个数据源，但要说明每个数据源的作用\n\n")

	sb.WriteString(fmt.Sprintf("用户查询：%s\n\n", query))

	sb.WriteString("可用数据源：\n")
	for _, ds := range dataSources {
		sb.WriteString(fmt.Sprintf("- ID: %d, 名称: %s, 类型: %s\n", ds.ID, ds.Name, ds.DBType))
	}

	sb.WriteString("\n请以JSON数组格式输出选中的数据源（如果查询意图明确，只选择最相关的1-2个数据源）：\n")
	sb.WriteString(`[
  {
    "data_source_id": 数据源ID,
    "data_source_name": "数据源名称",
    "reason": "选择原因（说明这个数据源能提供什么信息，为什么与查询相关）",
    "confidence": 0.95
  }
]`)

	sb.WriteString("\n【注意】请仔细分析查询意图，只选择真正需要的数据源。如果查询'企业名称'，不要选择'经营风险'数据源。}")

	return sb.String()
}

// buildTableMatchPrompt 构建表匹配Prompt（第二层）
func (s *llmService) buildTableMatchPrompt(tables []models.TableInfoForMatch, query string) string {
	var sb strings.Builder

	sb.WriteString("你是一个表选择和关联关系专家。请根据用户的查询意图，选择最相关的表，并建议表之间的关联关系。\n\n")
	sb.WriteString(fmt.Sprintf("用户查询：%s\n\n", query))

	sb.WriteString("可用表及其字段信息：\n")
	for _, t := range tables {
		desc := t.Description
		if desc == "" {
			desc = "无描述"
		}
		sb.WriteString(fmt.Sprintf("- 表名: %s, 说明: %s\n", t.TableName, desc))
		// 输出关键字段信息，帮助LLM确定关联关系
		if len(t.KeyFields) > 0 {
			sb.WriteString("  关键字段: ")
			for i, kf := range t.KeyFields {
				if i > 0 {
					sb.WriteString(", ")
				}
				sb.WriteString(fmt.Sprintf("%s(%s)", kf.FieldName, kf.FieldType))
				if kf.IsPrimary {
					sb.WriteString("[主键]")
				}
			}
			sb.WriteString("\n")
		}
		// 输出所有字段及其注释，帮助LLM根据字段含义选表
		if len(t.AllFields) > 0 {
			sb.WriteString("  字段列表: ")
			for i, f := range t.AllFields {
				if i > 0 {
					sb.WriteString(", ")
				}
				comment := f.Comment
				if comment != "" {
					sb.WriteString(fmt.Sprintf("%s(%s)", f.FieldName, comment))
				} else {
					sb.WriteString(f.FieldName)
				}
			}
			sb.WriteString("\n")
		}
	}

	// 分析并显示潜在的关联字段（出现在多个表中的字段）
	commonFields := s.findCommonFields(tables)
	if len(commonFields) > 0 {
		sb.WriteString("\n【可用的关联字段】以下字段在多个表中存在，可用于表关联：\n")
		for _, cf := range commonFields {
			sb.WriteString(fmt.Sprintf("- 字段名: %s, 存在于表: %s\n", cf.FieldName, strings.Join(cf.Tables, ", ")))
		}
	}

	sb.WriteString("\n【重要原则】\n")
	sb.WriteString("1. 第一张表作为主表，is_main_table 设为 true，join_type 和 join_on 留空\n")
	sb.WriteString("2. 后续表需要指定与主表或其他表的关联关系\n")
	sb.WriteString("3. join_type 可选值：LEFT, INNER, RIGHT\n")
	sb.WriteString("4. join_on 格式：\"表1.字段 = 表2.字段\"\n")
	sb.WriteString("5. **关联字段必须存在于两个表中**，请从上面的【可用的关联字段】中选择\n")
	sb.WriteString("6. **严禁编造不存在的字段**，只能使用上面列出的关键字段\n")
	sb.WriteString("7. 【重要】选表时必须根据字段列表中的注释来判断字段属于哪张表。例如：查询'核准日期'时，应选择字段注释为'核准日期'的表，而非注释为'年报时间'的表\n")
	sb.WriteString("8. 【重要】不要仅凭表名猜测字段归属，务必查看字段列表中的注释说明\n\n")

	sb.WriteString("【重要】reason 字段必须简洁，不超过50字，只说明为什么选中这张表。\n\n")

	sb.WriteString("【正确示例】\n")
	sb.WriteString("如果 company 和 company_basic 都有 entid 字段，则：\n")
	sb.WriteString("  \"join_on\": \"company.entid = company_basic.entid\"\n")
	sb.WriteString("如果 company 有 id 字段，company_basic 有 company_id 字段，则：\n")
	sb.WriteString("  \"join_on\": \"company.id = company_basic.company_id\"\n\n")

	sb.WriteString("请以JSON数组格式输出选中的表及其关联关系：\n")
	sb.WriteString(`[
  {
    "table_name": "主表名",
    "description": "表描述",
    "is_main_table": true,
    "join_type": "",
    "join_on": "",
    "reason": "选择原因",
    "confidence": 0.95
  },
  {
    "table_name": "关联表名",
    "description": "表描述",
    "is_main_table": false,
    "join_type": "LEFT",
    "join_on": "主表.关联字段 = 关联表.关联字段",
    "reason": "选择原因及关联原因",
    "confidence": 0.95
  }
]`)

	return sb.String()
}

// CommonFieldInfo 公共字段信息（用于表关联）
type CommonFieldInfo struct {
	FieldName string
	Tables    []string
}

// findCommonFields 找出在多个表中都存在的字段
func (s *llmService) findCommonFields(tables []models.TableInfoForMatch) []CommonFieldInfo {
	fieldTableMap := make(map[string][]string)

	for _, t := range tables {
		for _, kf := range t.KeyFields {
			fieldTableMap[kf.FieldName] = append(fieldTableMap[kf.FieldName], t.TableName)
		}
	}

	var commonFields []CommonFieldInfo
	for fieldName, tableNames := range fieldTableMap {
		if len(tableNames) > 1 {
			commonFields = append(commonFields, CommonFieldInfo{
				FieldName: fieldName,
				Tables:    tableNames,
			})
		}
	}

	return commonFields
}

// buildFieldMatchPrompt 构建字段匹配Prompt（第三层）
func (s *llmService) buildFieldMatchPrompt(tableName string, fields []models.FieldInfoForMatch, query string) string {
	var sb strings.Builder

	sb.WriteString("根据用户的查询，选择最合适的字段（可以选择多个），并建议筛选条件。\n\n")
	sb.WriteString(fmt.Sprintf("用户查询：%s\n\n", query))
	sb.WriteString(fmt.Sprintf("当前表名：%s\n\n", tableName))

	sb.WriteString("可用字段：\n")
	sb.WriteString("| 字段名 | 类型 | 说明 |\n")
	sb.WriteString("|--------|------|------|\n")
	for _, f := range fields {
		comment := f.Comment
		if comment == "" {
			comment = "-"
		}
		// 截断过长的注释
		if len(comment) > 30 {
			comment = comment[:30] + "..."
		}
		sb.WriteString(fmt.Sprintf("| %s | %s | %s |\n", f.FieldName, f.FieldType, comment))
	}

	sb.WriteString("\n重要说明：\n")
	sb.WriteString("1. 根据用户查询的意图，选择需要查询的字段和需要筛选的字段\n")
	sb.WriteString("2. operator 可选值：=, !=, >, <, >=, <=, LIKE, IN, BETWEEN\n")
	sb.WriteString("3. value 是筛选的具体值，根据查询意图推断\n")
	sb.WriteString("4. 如果是模糊查询，使用 LIKE 操作符，value 中可包含 % 通配符\n")
	sb.WriteString("5. 【重要】当 operator 为 IN 时，value 必须是JSON数组格式，如：[\"值1\", \"值2\"]，绝对不能使用逗号分隔的字符串\n")
	sb.WriteString("6. 【重要】当 operator 为 BETWEEN 时，value 必须是JSON数组格式且只有两个元素，如：[\"起始值\", \"结束值\"]，绝对不能使用逗号分隔的字符串\n")
	sb.WriteString("7. 【重要】当 operator 为 =, !=, >, <, >=, <=, LIKE 时，value 为字符串格式\n")
	sb.WriteString("8. 【重要】reason 字段必须简洁，不超过30字，只说明为什么选择这个字段\n")
	sb.WriteString("9. 【重要】避免对名称字段（如ENTNAME、NAME）进行模糊查询，除非查询明确要求按名称搜索\n")
	sb.WriteString("10. 【重要】状态、地区、行业等字段可能存储的是code码而非具体值。对于这类字段，请在value中填写用户描述的具体值（如\"存续\"、\"北京\"），系统会自动查询码表转换为code\n")
	sb.WriteString("11. 【重要】如果不确定字段的含义或应该填什么值，请将value留空，不要随意填写\n")
	sb.WriteString("12. 【重要】仔细区分字段含义，根据字段的comment说明选择正确字段。例如：ANCHEDATE是成立日期/年报日期，APPRDATE才是核准日期，不要混淆\n")
	sb.WriteString("13. 【重要】operator的值必须精确，不要包含多余空格，只能是以下值之一：=, !=, >, <, >=, <=, LIKE, IN, BETWEEN\n")
	sb.WriteString("14. 【最最重要】只为用户查询中明确提到的字段添加筛选条件（operator和value），绝对不要对用户未提及的字段自行推断添加筛选条件！绝对不要对updated、created、updated_at、created_at等系统时间字段添加筛选条件，除非用户明确提到了这些字段！例如：用户说'核准日期在4.15或4.16'，则只对核准日期字段添加条件，updated字段虽然也是时间类型但必须value留空\n")
	sb.WriteString("15. 【重要】如果当前表中没有用户查询中明确需要的字段，只选择需要展示的字段即可，value留空\n\n")

	sb.WriteString("请以JSON数组格式输出选中的字段及筛选条件：\n")
	sb.WriteString(`[
  {
    "table_name": "当前表名",
    "field_name": "字段名",
    "field_type": "字段类型",
    "comment": "字段说明",
    "operator": "IN",
    "value": ["值1", "值2"],
    "reason": "选择原因及筛选原因",
    "confidence": 0.95
  }
]`)
	sb.WriteString("\n正确示例：\n")
	sb.WriteString(`- IN操作符：{"operator": "IN", "value": ["2025-04-15", "2025-04-16"]}`)
	sb.WriteString("\n")
	sb.WriteString(`- BETWEEN操作符：{"operator": "BETWEEN", "value": ["2025-04-15 00:00:00", "2025-04-16 23:59:59"]}`)
	sb.WriteString("\n")
	sb.WriteString(`- 错误示例（禁止）：{"operator": "IN", "value": "2025-04-15,2025-04-16"}`)
	sb.WriteString("\n")

	return sb.String()
}

// ==================== 结果解析方法 ====================

// parseDataSourceMatchResults 解析数据源匹配结果（支持数组和单个对象）
func (s *llmService) parseDataSourceMatchResults(content string) ([]models.DataSourceMatchResult, error) {
	jsonStr := s.extractJSON(content)

	// 尝试解析为数组
	var results []models.DataSourceMatchResult
	err := json.Unmarshal([]byte(jsonStr), &results)
	if err == nil && len(results) > 0 {
		return results, nil
	}

	// 尝试解析为单个对象
	var singleResult models.DataSourceMatchResult
	err = json.Unmarshal([]byte(jsonStr), &singleResult)
	if err != nil {
		log.Printf("解析数据源匹配结果失败: %v, 原始内容: %s", err, content)
		return nil, fmt.Errorf("JSON解析失败: %v", err)
	}

	return []models.DataSourceMatchResult{singleResult}, nil
}

// parseTableMatchResults 解析表匹配结果（支持数组和单个对象）
func (s *llmService) parseTableMatchResults(content string) ([]models.TableMatchResult, error) {
	jsonStr := s.extractJSON(content)

	// 尝试解析为数组
	var results []models.TableMatchResult
	err := json.Unmarshal([]byte(jsonStr), &results)
	if err == nil && len(results) > 0 {
		return results, nil
	}

	// 尝试解析为单个对象
	var singleResult models.TableMatchResult
	err = json.Unmarshal([]byte(jsonStr), &singleResult)
	if err != nil {
		log.Printf("解析表匹配结果失败: %v, 原始内容: %s", err, content)
		return nil, fmt.Errorf("JSON解析失败: %v", err)
	}

	return []models.TableMatchResult{singleResult}, nil
}

// parseFieldMatchResults 解析字段匹配结果（支持数组和单个对象）
func (s *llmService) parseFieldMatchResults(content string) ([]models.FieldMatchResult, error) {
	jsonStr := s.extractJSON(content)
	log.Printf("【第三层】提取的JSON内容: %s", jsonStr)

	// 尝试解析为数组
	var results []models.FieldMatchResult
	err := json.Unmarshal([]byte(jsonStr), &results)
	if err == nil && len(results) > 0 {
		log.Printf("【第三层】成功解析为数组，数量=%d", len(results))
		return results, nil
	}

	if err != nil {
		log.Printf("【第三层】数组解析失败: %v, 将尝试单对象解析", err)
	}

	// 尝试解析为单个对象
	var singleResult models.FieldMatchResult
	err = json.Unmarshal([]byte(jsonStr), &singleResult)
	if err != nil {
		// 判断是否是"数组无法解析为对象"的错误
		if strings.Contains(err.Error(), "cannot unmarshal array") {
			log.Printf("【第三层】JSON是数组格式但解析失败，原始内容: %s, 提取后: %s", content, jsonStr)
			return nil, fmt.Errorf("JSON格式错误: LLM返回的JSON数组格式不正确，原始内容: %s", jsonStr)
		}
		log.Printf("解析字段匹配结果失败: %v, 原始内容: %s, 提取后: %s", err, content, jsonStr)
		return nil, fmt.Errorf("JSON解析失败: %v", err)
	}

	log.Printf("【第三层】成功解析为单个对象")
	return []models.FieldMatchResult{singleResult}, nil
}

// ==================== 三层匹配方法 ====================

// matchDataSources 第一层：匹配数据源（支持多选）
func (s *llmService) matchDataSources(ctx context.Context, config *models.LLMConfig, provider llm.Provider, dataSources []models.DataSource, query string) ([]models.DataSourceMatchResult, error) {
	log.Printf("【第一层】开始匹配数据源，查询=%s, 数据源数量=%d", query, len(dataSources))

	// 构建第一层Prompt
	prompt := s.buildDataSourceMatchPrompt(dataSources, query)

	// 发送LLM请求
	chatRequest := &llm.ChatRequest{
		Model: config.ModelName,
		Messages: []llm.ChatMessage{
			{Role: "system", Content: "你是一个数据源选择助手。根据用户的查询，选择最合适的数据源（可以选择多个）。请只返回JSON数组格式的结果，不要包含其他内容。"},
			{Role: "user", Content: prompt},
		},
		Temperature: config.Temperature,
		MaxTokens:   1000,
	}

	endpoint := config.APIEndpoint
	if endpoint == "" {
		endpoint = provider.GetDefaultEndpoint()
	}

	response, err := provider.Chat(ctx, config.APIKey, endpoint, chatRequest)
	if err != nil {
		log.Printf("【第一层】LLM请求失败: %v", err)
		return nil, fmt.Errorf("LLM请求失败: %v", err)
	}

	// 解析结果
	results, err := s.parseDataSourceMatchResults(response.Choices[0].Message.Content)
	if err != nil {
		log.Printf("【第一层】解析结果失败: %v", err)
		return nil, err
	}

	log.Printf("【第一层】完成：选中 %d 个数据源", len(results))
	for i, r := range results {
		log.Printf("  数据源%d: ID=%d, 名称=%s, 原因=%s", i+1, r.DataSourceID, r.DataSourceName, r.Reason)
	}
	return results, nil
}

// matchTables 第二层：匹配数据表（支持多选）
func (s *llmService) matchTables(ctx context.Context, config *models.LLMConfig, provider llm.Provider, dataSourceID uint, query string) ([]models.TableMatchResult, error) {
	log.Printf("【第二层】开始匹配表，数据源ID=%d, 查询=%s", dataSourceID, query)

	// 获取该数据源下的所有表
	tables, err := s.getTablesByDataSourceID(dataSourceID)
	if err != nil {
		return nil, err
	}

	if len(tables) == 0 {
		return nil, fmt.Errorf("数据源ID=%d 下没有可用的表", dataSourceID)
	}

	// 构建第二层Prompt
	prompt := s.buildTableMatchPrompt(tables, query)

	// 发送LLM请求
	chatRequest := &llm.ChatRequest{
		Model: config.ModelName,
		Messages: []llm.ChatMessage{
			{Role: "system", Content: "你是一个表选择助手。根据用户的查询，选择最合适的表（可以选择多个）。请只返回JSON数组格式的结果，不要包含其他内容。"},
			{Role: "user", Content: prompt},
		},
		Temperature: config.Temperature,
		MaxTokens:   1000,
	}

	endpoint := config.APIEndpoint
	if endpoint == "" {
		endpoint = provider.GetDefaultEndpoint()
	}

	response, err := provider.Chat(ctx, config.APIKey, endpoint, chatRequest)
	if err != nil {
		log.Printf("【第二层】LLM请求失败: %v", err)
		return nil, fmt.Errorf("LLM请求失败: %v", err)
	}

	// 解析结果
	results, err := s.parseTableMatchResults(response.Choices[0].Message.Content)
	if err != nil {
		log.Printf("【第二层】解析结果失败: %v", err)
		return nil, err
	}

	log.Printf("【第二层】完成：选中 %d 张表", len(results))
	for i, r := range results {
		log.Printf("  表%d: 名称=%s, 原因=%s", i+1, r.TableName, r.Reason)
	}
	return results, nil
}

// matchFields 第三层：匹配字段（支持多选）
func (s *llmService) matchFields(ctx context.Context, config *models.LLMConfig, provider llm.Provider, tableName string, query string) ([]models.FieldMatchResult, error) {
	log.Printf("【第三层】开始匹配字段，表=%s, 查询=%s", tableName, query)

	// 获取该表的字段信息
	fields, err := s.getFieldsByTableName(tableName)
	if err != nil {
		return nil, err
	}

	if len(fields) == 0 {
		return nil, fmt.Errorf("表 %s 下没有可用的字段", tableName)
	}

	// 构建第三层Prompt（传入表名）
	prompt := s.buildFieldMatchPrompt(tableName, fields, query)

	// 发送LLM请求
	chatRequest := &llm.ChatRequest{
		Model: config.ModelName,
		Messages: []llm.ChatMessage{
			{Role: "system", Content: "你是一个字段选择助手。根据用户的查询，选择最合适的字段（可以选择多个），并建议筛选条件。请只返回JSON数组格式的结果，不要包含其他内容。重要：只为用户查询中明确提到的字段添加筛选条件，绝对不要对updated、created等系统字段自行推断添加筛选条件。"},
			{Role: "user", Content: prompt},
		},
		Temperature: config.Temperature,
		MaxTokens:   1500,
	}

	endpoint := config.APIEndpoint
	if endpoint == "" {
		endpoint = provider.GetDefaultEndpoint()
	}

	response, err := provider.Chat(ctx, config.APIKey, endpoint, chatRequest)
	if err != nil {
		log.Printf("【第三层】LLM请求失败: %v", err)
		return nil, fmt.Errorf("LLM请求失败: %v", err)
	}

	// 解析结果
	results, err := s.parseFieldMatchResults(response.Choices[0].Message.Content)
	if err != nil {
		log.Printf("【第三层】解析结果失败: %v", err)
		return nil, err
	}

	// 验证LLM返回的字段是否真实存在于该表中
	validFields := make(map[string]bool)
	for _, f := range fields {
		validFields[f.FieldName] = true
	}
	var validResults []models.FieldMatchResult
	for _, r := range results {
		if !validFields[r.FieldName] {
			log.Printf("【警告】LLM返回的字段 %s 不存在于表 %s 中，已过滤", r.FieldName, tableName)
			continue
		}

		// 如果是码表字段且有值，查询码表获取code
		if s.codeTableService.IsCodeField(r.FieldName) && r.Value != nil {
			// 处理字符串类型的值
			if strValue, ok := r.Value.(string); ok && strValue != "" {
				code, err := s.codeTableService.QueryCodeByName(r.FieldName, strValue)
				if err != nil {
					log.Printf("【警告】查询码表失败（字段=%s，值=%s）: %v", r.FieldName, strValue, err)
					continue
				}
				log.Printf("【码表转换】字段=%s，原值=%s，code=%s", r.FieldName, strValue, code)
				r.Value = code
			}
			// 数组类型的值暂不进行码表转换
		}

		validResults = append(validResults, r)
	}

	log.Printf("【第三层】完成：选中 %d 个字段（过滤前 %d 个）", len(validResults), len(results))
	for i, r := range validResults {
		log.Printf("  字段%d: 名称=%s, 类型=%s, 操作符=%s, 值=%s, 原因=%s",
			i+1, r.FieldName, r.FieldType, r.Operator, r.Value, r.Reason)
	}
	return validResults, nil
}

// ==================== SmartParse 方法 ====================

// SmartParse 智能解析用户查询（三层路由架构）
func (s *llmService) SmartParse(ctx context.Context, request *models.SmartParseRequest) (*models.SmartParseResult, error) {
	log.Printf("========== 智能解析开始 ==========")
	log.Printf("请求参数：LLM配置ID=%d, 查询=%s", request.LLMConfigID, request.Query)

	// 1. 获取LLM配置
	config, err := s.configRepo.GetByID(request.LLMConfigID)
	if err != nil {
		log.Printf("获取LLM配置失败: %v", err)
		return nil, fmt.Errorf("LLM配置不存在: %v", err)
	}

	if !config.IsActive {
		log.Printf("LLM配置未启用: ID=%d", config.ID)
		return nil, fmt.Errorf("LLM配置未启用")
	}

	// 2. 获取提供商
	provider := s.getProvider(config.Provider)
	if provider == nil {
		log.Printf("不支持的提供商: %s", config.Provider)
		return nil, fmt.Errorf("不支持的提供商: %s", config.Provider)
	}

	// 3. 获取所有数据源
	dataSources, _, err := s.dataSourceRepo.FindAll(1, 1000)
	if err != nil {
		log.Printf("获取数据源失败: %v", err)
		return nil, fmt.Errorf("获取数据源失败: %v", err)
	}

	if len(dataSources) == 0 {
		log.Printf("没有可用的数据源")
		return nil, fmt.Errorf("没有可用的数据源")
	}

	log.Printf("共有 %d 个数据源可供选择", len(dataSources))

	// 4. 第一层：匹配数据源（支持多选）
	dsResults, err := s.matchDataSources(ctx, config, provider, dataSources, request.Query)
	if err != nil {
		log.Printf("第一层匹配失败: %v", err)
		return nil, fmt.Errorf("第一层匹配失败: %v", err)
	}

	// 5. 第二层：为每个数据源匹配表
	var allTableResults []struct {
		DataSourceID   uint
		DataSourceName string
		Tables         []models.TableMatchResult
	}

	for _, dsResult := range dsResults {
		tableResults, err := s.matchTables(ctx, config, provider, dsResult.DataSourceID, request.Query)
		if err != nil {
			log.Printf("第二层匹配失败（数据源ID=%d）: %v", dsResult.DataSourceID, err)
			continue
		}
		allTableResults = append(allTableResults, struct {
			DataSourceID   uint
			DataSourceName string
			Tables         []models.TableMatchResult
		}{
			DataSourceID:   dsResult.DataSourceID,
			DataSourceName: dsResult.DataSourceName,
			Tables:         tableResults,
		})
	}

	if len(allTableResults) == 0 {
		return nil, fmt.Errorf("没有找到匹配的表")
	}

	// 6. 第三层：为每张表匹配字段
	var tableSources []models.TableSourceParse
	var filters []models.FilterCondition
	var explanations []string

	for _, tr := range allTableResults {
		for _, table := range tr.Tables {
			fieldResults, err := s.matchFields(ctx, config, provider, table.TableName, request.Query)
			if err != nil {
				log.Printf("第三层匹配失败（表=%s）: %v", table.TableName, err)
				continue
			}

			joinType := table.JoinType
			joinOn := table.JoinOn
			if table.IsMainTable {
				joinType = ""
				joinOn = ""
			}

			// 收集选中的字段名
			selectedFields := make([]string, 0, len(fieldResults))
			for _, field := range fieldResults {
				// 验证字段所属表是否正确
				if field.TableName != table.TableName {
					log.Printf("【警告】字段 %s 属于表 %s，但当前处理的是表 %s，跳过该字段",
						field.FieldName, field.TableName, table.TableName)
					continue
				}
				selectedFields = append(selectedFields, field.FieldName)
				// 检查Value是否为有效值（非nil、非空字符串、非空数组）
				if field.Value != nil {
					// 处理不同类型的Value
					switch v := field.Value.(type) {
					case string:
						// 字符串类型：非空才添加
						if v != "" {
							filters = append(filters, models.FilterCondition{
								Field:    fmt.Sprintf("%s.%s", field.TableName, field.FieldName),
								Operator: field.Operator,
								Value:    field.Value,
							})
						}
					case []interface{}:
						// 数组类型：非空才添加
						if len(v) > 0 {
							filters = append(filters, models.FilterCondition{
								Field:    fmt.Sprintf("%s.%s", field.TableName, field.FieldName),
								Operator: field.Operator,
								Value:    field.Value,
							})
						}
					default:
						// 其他类型：直接添加
						filters = append(filters, models.FilterCondition{
							Field:    fmt.Sprintf("%s.%s", field.TableName, field.FieldName),
							Operator: field.Operator,
							Value:    field.Value,
						})
					}
				}
			}

			tableSources = append(tableSources, models.TableSourceParse{
				TableName:      table.TableName,
				JoinType:       joinType,
				JoinOn:         joinOn,
				SelectedFields: selectedFields,
			})

			// 按表聚合说明
			fieldNames := strings.Join(selectedFields, "、")
			explanations = append(explanations, fmt.Sprintf("%s：%s；选择字段：%s",
				table.TableName, table.Reason, fieldNames))
		}
	}

	if len(tableSources) == 0 {
		return nil, fmt.Errorf("没有找到匹配的字段")
	}

	// 7. 去除LLM自行推断的多余筛选条件
	filters = s.removeDuplicateFilters(filters)

	// 8. 构建最终结果
	// 使用第一个数据源的ID作为主数据源ID
	result := &models.SmartParseResult{
		DataSourceID: dsResults[0].DataSourceID,
		TableSources: tableSources,
		Filters:      filters,
		SampleCount:  100,
		Explanation:  strings.Join(explanations, "；"),
	}

	log.Printf("========== 智能解析成功 ==========")
	log.Printf("结果：数据源数=%d, 表数=%d, 筛选条件数=%d",
		len(dsResults), len(tableSources), len(filters))

	// 打印filters详细信息
	for i, f := range filters {
		log.Printf("Filter %d: Field=%s, Operator=%s, Value类型=%T, Value=%v",
			i+1, f.Field, f.Operator, f.Value, f.Value)
	}

	return result, nil
}

// removeDuplicateFilters 去除LLM自行推断的多余筛选条件
// 当多个筛选条件使用相同的值时，移除通用系统字段（如updated、created等）上的条件
// 保留与用户查询语义最相关的业务字段条件
func (s *llmService) removeDuplicateFilters(filters []models.FilterCondition) []models.FilterCondition {
	if len(filters) <= 1 {
		return filters
	}

	// 通用系统字段黑名单：这些字段通常是数据库自动维护的，
	// LLM容易对这类字段自行推断添加与业务字段相同的筛选条件
	systemFields := map[string]bool{
		"updated":    true,
		"created":    true,
		"updated_at": true,
		"created_at": true,
		"update_time": true,
		"create_time": true,
		"modify_time": true,
		"deleted_at":  true,
	}

	// 将filter的value序列化为字符串，用于比较两个filter的值是否相同
	valueKey := func(v interface{}) string {
		b, _ := json.Marshal(v)
		return string(b)
	}

	// 按值分组：找出使用了相同筛选值的条件组
	valueGroups := make(map[string][]int) // key=序列化值, value=filter索引列表
	for i, f := range filters {
		key := valueKey(f.Value)
		valueGroups[key] = append(valueGroups[key], i)
	}

	// 需要移除的filter索引
	removeIndices := make(map[int]bool)

	for _, indices := range valueGroups {
		if len(indices) <= 1 {
			continue
		}

		// 在同一值组中，找出哪些是通用系统字段
		var systemIndices []int
		var businessIndices []int
		for _, idx := range indices {
			// 提取字段名（去掉表名前缀）
			fieldName := filters[idx].Field
			if parts := strings.Split(fieldName, "."); len(parts) == 2 {
				fieldName = parts[1]
			}
			fieldName = strings.ToLower(strings.TrimSpace(fieldName))

			if systemFields[fieldName] {
				systemIndices = append(systemIndices, idx)
			} else {
				businessIndices = append(businessIndices, idx)
			}
		}

		// 如果同一值组中既有业务字段又有系统字段，移除系统字段的筛选条件
		// 因为业务字段更可能与用户查询直接相关，系统字段的条件是LLM自行推断的
		if len(businessIndices) > 0 && len(systemIndices) > 0 {
			for _, idx := range systemIndices {
				removeIndices[idx] = true
				log.Printf("【去重】移除通用系统字段的冗余筛选条件: Field=%s, Value=%v", filters[idx].Field, filters[idx].Value)
			}
		}
	}

	if len(removeIndices) == 0 {
		return filters
	}

	var result []models.FilterCondition
	for i, f := range filters {
		if !removeIndices[i] {
			result = append(result, f)
		}
	}

	log.Printf("【去重】原始筛选条件数=%d, 移除数=%d, 保留数=%d", len(filters), len(removeIndices), len(result))
	return result
}
