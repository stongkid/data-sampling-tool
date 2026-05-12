# 架构设计文档

## 1. 系统架构概述

### 1.1 架构模式
本系统采用前后端分离的架构模式，前端和后端通过 RESTful API 进行通信。

### 1.2 架构图

```
┌─────────────────────────────────────────────────────────┐
│                        浏览器                             │
│                   (React + Ant Design)                   │
└────────────────────┬────────────────────────────────────┘
                     │ HTTP/HTTPS
                     │ RESTful API
┌────────────────────▼────────────────────────────────────┐
│                      后端服务                            │
│                    (Go + Gin)                            │
│  ┌──────────────────────────────────────────────────┐  │
│  │              Controller 层                       │  │
│  │         (路由处理、请求验证、响应封装)              │  │
│  └────────────────┬─────────────────────────────────┘  │
│  ┌────────────────▼─────────────────────────────────┐  │
│  │              Service 层                           │  │
│  │         (业务逻辑、数据处理、事务管理)              │  │
│  └────────────────┬─────────────────────────────────┘  │
│  ┌────────────────▼─────────────────────────────────┐  │
│  │           Repository/DAO 层                       │  │
│  │         (数据库操作、数据访问抽象)                  │  │
│  └────────────────┬─────────────────────────────────┘  │
└───────────────────┼───────────────────────────────────┘
                    │
┌───────────────────▼───────────────────────────────────┐
│                   SQLite 数据库                        │
│              (存储配置信息)                            │
└───────────────────────────────────────────────────────┘
```

### 1.3 技术架构分层

#### 前端架构
- **展示层**：React 组件 + Ant Design UI
- **状态管理**：React Hooks + Context API
- **API 层**：Axios HTTP 客户端
- **路由层**：React Router

#### 后端架构
- **Controller 层**：处理 HTTP 请求和响应，参数验证
- **Service 层**：实现业务逻辑，调用 Repository 层
- **Repository/DAO 层**：数据库操作，使用 GORM
- **Model 层**：数据模型定义

### 1.4 部署架构
- 前端：静态文件部署（Nginx/Apache）
- 后端：独立服务部署（端口 8080）
- 数据库：SQLite 文件存储

## 2. API 接口规范

### 2.1 基础规范

#### 2.1.1 URL 规范
- 基础路径：`/api/v1`
- 使用小写字母和连字符
- 资源使用复数形式

示例：
```
GET    /api/v1/data-sources
POST   /api/v1/data-sources
GET    /api/v1/data-sources/:id
PUT    /api/v1/data-sources/:id
DELETE /api/v1/data-sources/:id
```

#### 2.1.2 HTTP 方法规范
- `GET`：查询资源
- `POST`：创建资源
- `PUT`：更新资源（全量更新）
- `PATCH`：更新资源（部分更新）
- `DELETE`：删除资源

#### 2.1.3 请求头规范
```
Content-Type: application/json
Accept: application/json
```

#### 2.1.4 响应格式规范
成功响应：
```json
{
  "code": 200,
  "message": "success",
  "data": {}
}
```

失败响应：
```json
{
  "code": 400,
  "message": "error message",
  "data": null
}
```

### 2.2 数据源管理接口

#### 2.2.1 获取数据源列表
```
GET /api/v1/data-sources
```

**请求参数**：
- `page`（可选）：页码，默认 1
- `pageSize`（可选）：每页数量，默认 10
- `keyword`（可选）：搜索关键词

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "name": "生产数据库",
        "dbType": "mysql",
        "host": "192.168.1.100",
        "port": 3306,
        "database": "production",
        "username": "root",
        "createdAt": "2024-01-01T00:00:00Z",
        "updatedAt": "2024-01-01T00:00:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "pageSize": 10
  }
}
```

#### 2.2.2 创建数据源
```
POST /api/v1/data-sources
```

**请求体**：
```json
{
  "name": "生产数据库",
  "dbType": "mysql",
  "host": "192.168.1.100",
  "port": 3306,
  "database": "production",
  "username": "root",
  "password": "password123"
}
```

**响应示例**：
```json
{
  "code": 200,
  "message": "创建成功",
  "data": {
    "id": 1,
    "name": "生产数据库",
    "dbType": "mysql",
    "host": "192.168.1.100",
    "port": 3306,
    "database": "production",
    "username": "root",
    "createdAt": "2024-01-01T00:00:00Z",
    "updatedAt": "2024-01-01T00:00:00Z"
  }
}
```

#### 2.2.3 获取数据源详情
```
GET /api/v1/data-sources/:id
```

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "name": "生产数据库",
    "dbType": "mysql",
    "host": "192.168.1.100",
    "port": 3306,
    "database": "production",
    "username": "root",
    "createdAt": "2024-01-01T00:00:00Z",
    "updatedAt": "2024-01-01T00:00:00Z"
  }
}
```

#### 2.2.4 更新数据源
```
PUT /api/v1/data-sources/:id
```

**请求体**：
```json
{
  "name": "生产数据库",
  "dbType": "mysql",
  "host": "192.168.1.100",
  "port": 3306,
  "database": "production",
  "username": "root",
  "password": "password123"
}
```

**响应示例**：
```json
{
  "code": 200,
  "message": "更新成功",
  "data": {
    "id": 1,
    "name": "生产数据库",
    "dbType": "mysql",
    "host": "192.168.1.100",
    "port": 3306,
    "database": "production",
    "username": "root",
    "createdAt": "2024-01-01T00:00:00Z",
    "updatedAt": "2024-01-01T10:00:00Z"
  }
}
```

#### 2.2.5 删除数据源
```
DELETE /api/v1/data-sources/:id
```

**响应示例**：
```json
{
  "code": 200,
  "message": "删除成功",
  "data": null
}
```

#### 2.2.6 测试数据源连接
```
POST /api/v1/data-sources/:id/test
```

**响应示例**：
```json
{
  "code": 200,
  "message": "连接成功",
  "data": {
    "success": true,
    "message": "数据库连接正常"
  }
}
```

### 2.3 字段映射接口

#### 2.3.1 获取映射模板列表
```
GET /api/v1/field-mappings
```

**请求参数**：
- `page`（可选）：页码，默认 1
- `pageSize`（可选）：每页数量，默认 10
- `dataSourceId`（可选）：数据源 ID
- `keyword`（可选）：搜索关键词

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "dataSourceId": 1,
        "dataSourceName": "生产数据库",
        "tableName": "users",
        "mappings": [
          {
            "actualField": "user_id",
            "standardField": "id"
          },
          {
            "actualField": "user_name",
            "standardField": "name"
          }
        ],
        "createdAt": "2024-01-01T00:00:00Z",
        "updatedAt": "2024-01-01T00:00:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "pageSize": 10
  }
}
```

#### 2.3.2 创建映射模板
```
POST /api/v1/field-mappings
```

**请求体**：
```json
{
  "dataSourceId": 1,
  "tableName": "users",
  "mappings": [
    {
      "actualField": "user_id",
      "standardField": "id"
    },
    {
      "actualField": "user_name",
      "standardField": "name"
    }
  ]
}
```

**响应示例**：
```json
{
  "code": 200,
  "message": "创建成功",
  "data": {
    "id": 1,
    "dataSourceId": 1,
    "dataSourceName": "生产数据库",
    "tableName": "users",
    "mappings": [
      {
        "actualField": "user_id",
        "standardField": "id"
      },
      {
        "actualField": "user_name",
        "standardField": "name"
      }
    ],
    "createdAt": "2024-01-01T00:00:00Z",
    "updatedAt": "2024-01-01T00:00:00Z"
  }
}
```

#### 2.3.3 获取映射模板详情
```
GET /api/v1/field-mappings/:id
```

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "dataSourceId": 1,
    "dataSourceName": "生产数据库",
    "tableName": "users",
    "mappings": [
      {
        "actualField": "user_id",
        "standardField": "id"
      },
      {
        "actualField": "user_name",
        "standardField": "name"
      }
    ],
    "createdAt": "2024-01-01T00:00:00Z",
    "updatedAt": "2024-01-01T00:00:00Z"
  }
}
```

#### 2.3.4 更新映射模板
```
PUT /api/v1/field-mappings/:id
```

**请求体**：
```json
{
  "dataSourceId": 1,
  "tableName": "users",
  "mappings": [
    {
      "actualField": "user_id",
      "standardField": "id"
    },
    {
      "actualField": "user_name",
      "standardField": "name"
    }
  ]
}
```

**响应示例**：
```json
{
  "code": 200,
  "message": "更新成功",
  "data": {
    "id": 1,
    "dataSourceId": 1,
    "dataSourceName": "生产数据库",
    "tableName": "users",
    "mappings": [
      {
        "actualField": "user_id",
        "standardField": "id"
      },
      {
        "actualField": "user_name",
        "standardField": "name"
      }
    ],
    "createdAt": "2024-01-01T00:00:00Z",
    "updatedAt": "2024-01-01T10:00:00Z"
  }
}
```

#### 2.3.5 删除映射模板
```
DELETE /api/v1/field-mappings/:id
```

**响应示例**：
```json
{
  "code": 200,
  "message": "删除成功",
  "data": null
}
```

#### 2.3.6 获取数据源表列表
```
GET /api/v1/data-sources/:id/tables
```

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": [
    "users",
    "orders",
    "products"
  ]
}
```

#### 2.3.7 获取表字段列表
```
GET /api/v1/data-sources/:id/tables/:tableName/fields
```

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "fieldName": "user_id",
      "fieldType": "INT",
      "nullable": false,
      "comment": "用户ID"
    },
    {
      "fieldName": "user_name",
      "fieldType": "VARCHAR(100)",
      "nullable": true,
      "comment": "用户名"
    }
  ]
}
```

### 2.4 抽样任务接口

#### 2.4.1 执行抽样任务
```
POST /api/v1/sampling-tasks
```

**请求体**：
```json
{
  "dataSourceId": 1,
  "mappingId": 1,
  "filters": [
    {
      "field": "name",
      "operator": "like",
      "value": "张%"
    }
  ],
  "sampleSize": 100
}
```

**响应示例**：
```json
{
  "code": 200,
  "message": "抽样成功",
  "data": {
    "taskId": "task-123456",
    "totalRecords": 100,
    "sampledRecords": 100,
    "data": [
      {
        "id": 1,
        "name": "张三",
        "age": 25
      },
      {
        "id": 2,
        "name": "张四",
        "age": 30
      }
    ]
  }
}
```

#### 2.4.2 导出抽样结果
```
GET /api/v1/sampling-tasks/:taskId/export
```

**响应**：
- Content-Type: `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`
- 文件名：`sampling-result-{taskId}.xlsx`

## 3. 数据模型设计

### 3.1 数据库表设计

#### 3.1.1 data_sources 表
存储数据源连接信息。

| 字段名 | 类型 | 说明 | 约束 |
|--------|------|------|------|
| id | INTEGER | 主键 | PRIMARY KEY, AUTO_INCREMENT |
| name | VARCHAR(100) | 数据源名称 | NOT NULL |
| db_type | VARCHAR(20) | 数据库类型 | NOT NULL |
| host | VARCHAR(255) | 主机地址 | NOT NULL |
| port | INTEGER | 端口号 | NOT NULL |
| database | VARCHAR(100) | 数据库名 | NOT NULL |
| username | VARCHAR(100) | 用户名 | NOT NULL |
| password | VARCHAR(255) | 密码（加密） | NOT NULL |
| created_at | DATETIME | 创建时间 | NOT NULL |
| updated_at | DATETIME | 更新时间 | NOT NULL |

**索引**：
- `idx_name`：name 字段索引
- `idx_db_type`：db_type 字段索引

#### 3.1.2 field_mappings 表
存储字段映射配置。

| 字段名 | 类型 | 说明 | 约束 |
|--------|------|------|------|
| id | INTEGER | 主键 | PRIMARY KEY, AUTO_INCREMENT |
| data_source_id | INTEGER | 数据源 ID | FOREIGN KEY, NOT NULL |
| table_name | VARCHAR(100) | 表名 | NOT NULL |
| actual_field | VARCHAR(100) | 实际字段名 | NOT NULL |
| standard_field | VARCHAR(100) | 标准字段名 | NOT NULL |
| created_at | DATETIME | 创建时间 | NOT NULL |
| updated_at | DATETIME | 更新时间 | NOT NULL |

**索引**：
- `idx_data_source_id`：data_source_id 字段索引
- `idx_table_name`：table_name 字段索引
- `idx_data_source_table`：data_source_id + table_name 复合索引

**外键**：
- `fk_data_source_id`：关联 data_sources.id

### 3.2 Go 数据模型

#### 3.2.1 DataSource 模型
```go
type DataSource struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    Name      string    `gorm:"size:100;not null" json:"name"`
    DBType    string    `gorm:"size:20;not null" json:"dbType"`
    Host      string    `gorm:"size:255;not null" json:"host"`
    Port      int       `gorm:"not null" json:"port"`
    Database  string    `gorm:"size:100;not null" json:"database"`
    Username  string    `gorm:"size:100;not null" json:"username"`
    Password  string    `gorm:"size:255;not null" json:"-"`
    CreatedAt time.Time `gorm:"not null" json:"createdAt"`
    UpdatedAt time.Time `gorm:"not null" json:"updatedAt"`
}
```

#### 3.2.2 FieldMapping 模型
```go
type FieldMapping struct {
    ID            uint      `gorm:"primaryKey" json:"id"`
    DataSourceID  uint      `gorm:"not null" json:"dataSourceId"`
    TableName     string    `gorm:"size:100;not null" json:"tableName"`
    ActualField   string    `gorm:"size:100;not null" json:"actualField"`
    StandardField string    `gorm:"size:100;not null" json:"standardField"`
    CreatedAt     time.Time `gorm:"not null" json:"createdAt"`
    UpdatedAt     time.Time `gorm:"not null" json:"updatedAt"`
}
```

### 3.3 TypeScript 类型定义

#### 3.3.1 DataSource 类型
```typescript
interface DataSource {
  id: number;
  name: string;
  dbType: string;
  host: string;
  port: number;
  database: string;
  username: string;
  createdAt: string;
  updatedAt: string;
}
```

#### 3.3.2 FieldMapping 类型
```typescript
interface FieldMapping {
  id: number;
  dataSourceId: number;
  dataSourceName?: string;
  tableName: string;
  mappings: Array<{
    actualField: string;
    standardField: string;
  }>;
  createdAt: string;
  updatedAt: string;
}
```

## 4. 后端代码结构

### 4.1 目录结构
```
backend/
├── main.go              # 入口文件
├── go.mod              # 依赖管理
├── config/             # 配置文件
│   └── config.go      # 配置定义
├── controllers/        # 控制器层
│   ├── data_source_controller.go
│   ├── field_mapping_controller.go
│   └── sampling_controller.go
├── services/          # 服务层
│   ├── data_source_service.go
│   ├── field_mapping_service.go
│   └── sampling_service.go
├── models/            # 数据模型
│   ├── data_source.go
│   └── field_mapping.go
├── repositories/      # 数据访问层
│   ├── data_source_repository.go
│   └── field_mapping_repository.go
└── utils/             # 工具类
    ├── response.go    # 响应封装
    └── database.go    # 数据库连接
```

### 4.2 分层说明

#### Controller 层
- 处理 HTTP 请求和响应
- 参数验证
- 调用 Service 层
- 封装响应数据

#### Service 层
- 实现业务逻辑
- 调用 Repository 层
- 事务管理
- 数据处理

#### Repository/DAO 层
- 数据库操作
- 使用 GORM
- 数据访问抽象

## 5. 前端代码结构

### 5.1 目录结构
```
frontend/
├── package.json        # 依赖管理
├── vite.config.ts     # Vite 配置
├── tsconfig.json      # TypeScript 配置
├── index.html         # HTML 入口
└── src/
    ├── main.tsx       # 应用入口
    ├── App.tsx        # 根组件
    ├── api/           # API 层
    │   ├── request.ts # Axios 配置
    │   ├── data-source-api.ts
    │   ├── field-mapping-api.ts
    │   └── sampling-api.ts
    ├── pages/         # 页面组件
    │   ├── DataSourceList.tsx
    │   ├── DataSourceForm.tsx
    │   ├── FieldMappingList.tsx
    │   ├── FieldMappingForm.tsx
    │   └── SamplingTask.tsx
    ├── components/    # 公共组件
    │   ├── Layout.tsx
    │   ├── Header.tsx
    │   └── Sidebar.tsx
    └── types/         # 类型定义
        ├── index.ts
        └── api-types.ts
```

### 5.2 分层说明

#### API 层
- 封装 HTTP 请求
- 定义 API 接口
- 统一错误处理

#### Pages 层
- 页面级组件
- 业务逻辑实现
- 状态管理

#### Components 层
- 可复用组件
- UI 组件封装
- 布局组件

## 6. 安全设计

### 6.1 数据安全
- 数据源密码加密存储
- SQL 注入防护（使用参数化查询）
- XSS 防护（前端输入验证）

### 6.2 访问控制
- CORS 跨域配置
- 请求频率限制
- 错误信息脱敏

## 7. 性能优化

### 7.1 后端优化
- 数据库连接池
- 查询结果缓存
- 分页查询
- 索引优化

### 7.2 前端优化
- 组件懒加载
- 请求防抖节流
- 虚拟滚动
- 图片懒加载

## 8. 错误处理

### 8.1 错误码定义
- `200`：成功
- `400`：请求参数错误
- `401`：未授权
- `403`：禁止访问
- `404`：资源不存在
- `500`：服务器内部错误

### 8.2 错误响应格式
```json
{
  "code": 400,
  "message": "参数错误：name 不能为空",
  "data": null
}
```