// API响应基础类型
export interface ApiResponse<T = any> {
  code: number
  message: string
  data: T
}

// 数据源类型
export interface DataSource {
  id: number
  name: string
  db_type: string
  host: string
  port: number
  database: string
  username: string
  password: string
  is_code_source?: boolean
  created_at: string
  updated_at: string
}

// 数据源请求类型
export interface DataSourceRequest {
  name: string
  db_type: string
  host: string
  port: number
  database: string
  username: string
  password: string
  is_code_source?: boolean
}

// 字段信息类型
export interface FieldInfo {
  field_name?: string
  field_type: string
  nullable: boolean
  comment: string
}

// 表信息类型
export interface TableInfo {
  table_name: string
  comment: string
}

// 表数据源类型（用于多表抽样）
export interface TableSource {
  id?: number
  task_id?: number
  data_source_id: number
  table_name: string
  join_type: string // left, inner, right
  join_on: string
  created_at?: string
}

// 抽样任务类型
export interface SamplingTask {
  id: number
  name: string
  description?: string
  sample_count: number
  filters?: string
  custom_sql?: string
  strategy?: string
  status: string
  result?: string
  created_at: string
  updated_at: string
  table_sources?: TableSource[]
}

// 筛选条件类型
export interface FilterCondition {
  field: string
  operator: string
  value: any
  logic?: string // AND, OR
}

// 抽样请求类型
export interface SamplingRequest {
  name: string
  description?: string
  sample_count: number
  filters?: FilterCondition[]
  table_sources: TableSource[]
  custom_sql?: string
  strategy?: string
}

// 表映射类型
export interface TableMapping {
  id?: number
  data_source_id?: number
  table_name?: string
  description?: string
  created_at?: string
  updated_at?: string
}

// 字段映射类型
export interface FieldMapping {
  id?: number
  table_mapping_id?: number
  field_name?: string
  field_type?: string
  description?: string
  is_key_field?: boolean
  created_at?: string
  updated_at?: string
}

// LLM配置类型
export interface LLMConfig {
  id: number
  name: string
  provider: string
  api_key?: string
  api_endpoint?: string
  model_name: string
  temperature: number
  max_tokens: number
  is_active: boolean
  created_at: string
  updated_at: string
}

// LLM配置请求类型
export interface LLMConfigRequest {
  name: string
  provider: string
  api_key?: string
  api_endpoint?: string
  model_name: string
  temperature?: number
  max_tokens?: number
  is_active?: boolean
}

// LLM提供商信息
export interface LLMProviderInfo {
  value: string
  label: string
  default_url: string
  models: string[]
}

// 智能解析请求类型
export interface SmartParseRequest {
  query: string
  llm_config_id: number
  data_source_ids?: number[]
}

// 表数据源解析结果
export interface TableSourceParse {
  table_name: string
  join_type: string
  join_on: string
  selected_fields?: string[]
}

// 智能解析结果类型
export interface SmartParseResult {
  data_source_id: number
  table_sources: TableSourceParse[]
  filters: FilterCondition[]
  sample_count: number
  explanation: string
}