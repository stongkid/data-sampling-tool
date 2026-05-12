# 数据采样工具 (Data Sampling Tool)

一款基于 Web 的企业级数据抽样工具，支持多数据源管理、智能 SQL 生成、多策略数据抽样，帮助数据分析师和开发人员快速从数据库中抽取样本数据。

## 功能特性

### 数据源管理
- 支持 **MySQL** 和 **PostgreSQL** 两种数据库类型
- 数据源的增删改查
- 在线测试数据库连接
- 支持标记码表数据源，用于智能解析时的 code 值查询

### 表结构管理
- 查看数据源下的所有表及字段信息
- 建立表映射关系，为表添加业务描述
- 建立字段映射关系，标记关键字段（主键、外键等）
- 批量保存/删除表映射和字段映射
- 导出表结构信息为 CSV 文件

### LLM 配置管理
- 支持 **DeepSeek** 和 **智谱AI** 两大 LLM 提供商
- 提供商与模型联动选择
- 在线测试 LLM 连接
- API Key 脱敏展示，保障安全

### 智能解析（核心 AI 功能）
通过大语言模型将自然语言查询自动解析为抽样配置，采用三层路由架构：

1. **数据源匹配** — LLM 根据用户描述自动选择最相关的数据源
2. **表匹配** — 自动识别相关表并建议表之间的 JOIN 关联关系
3. **字段匹配** — 自动选择查询字段和筛选条件，支持码表值自动转换

例如输入：*"抽取北京市海淀区新注册的软件企业50家"*，系统自动解析为结构化抽样配置。

### 抽样任务管理
- **多表关联抽样** — 支持 LEFT JOIN、INNER JOIN、RIGHT JOIN
- **灵活筛选条件** — 支持 =、!=、>、>=、<、<=、LIKE、BETWEEN、IN 等操作符
- **四种抽样策略**：
  - `auto`（自动选择）— 根据数据量自动选择最优策略
  - `offset`（偏移量方式）— 适合千万级以下数据
  - `primary_key`（主键范围方式）— 基于主键分段随机抽样，适合亿级数据
  - `random_id`（随机ID方式）— 随机生成 ID 列表查询，适合 ID 连续的大表
- **SQL 在线编辑** — 支持手动编辑和保存 SQL
- **任务重新执行** — 编辑 SQL 后重新执行
- **结果导出** — 支持导出为 Excel 文件

## 技术栈

### 后端
| 技术 | 用途 |
|------|------|
| Go 1.24 | 编程语言 |
| Gin | HTTP Web 框架 |
| GORM | ORM 框架 |
| SQLite | 本地元数据存储 |
| MySQL Driver | 目标数据源连接 |
| Excelize | Excel 文件生成 |

### 前端
| 技术 | 用途 |
|------|------|
| React 18 | UI 框架 |
| TypeScript | 类型安全 |
| Ant Design 5 | 组件库 |
| Vite | 构建工具 |
| Axios | HTTP 客户端 |
| React Router 6 | 路由管理 |

## 快速开始

### 前置要求
- Go 1.24+
- Node.js 18+
- MySQL 5.7+（目标数据源）

### 1. 启动后端

```bash
cd backend

# 安装依赖
go mod tidy

# 启动服务（默认端口 8081）
go run main.go
```

### 2. 启动前端

```bash
cd frontend

# 安装依赖
npm install

# 启动开发服务器（默认端口 5173）
npm run dev
```

### 3. 访问应用

打开浏览器访问 `http://localhost:5173`

## 配置说明

### 后端配置（backend/config.json）

```json
{
  "server_port": "8081",
  "proxy_enabled": false,
  "http_proxy": "",
  "https_proxy": "",
  "code_table_field_mappings": [
    { "code": "code", "name": "name", "level": "level" },
    { "code": "key", "name": "value" },
    { "code": "id", "name": "label" }
  ]
}
```

| 配置项 | 说明 | 默认值 |
|--------|------|--------|
| `server_port` | 服务端口 | `8081` |
| `proxy_enabled` | 是否启用代理 | `false` |
| `http_proxy` | HTTP 代理地址 | 空 |
| `https_proxy` | HTTPS 代理地址 | 空 |
| `code_table_field_mappings` | 码表字段映射优先级配置 | 见上 |

配置加载优先级：默认值 < 配置文件(`config.json`) < 环境变量

### 前端配置（frontend/src/api/config.ts）

```typescript
// API 基础地址
const API_BASE_URL = 'http://localhost:8081/api/v1';
```

## API 接口概览

所有接口前缀为 `/api/v1`，共 **33 个 RESTful 接口**。

### 数据源管理
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/data-sources` | 分页查询数据源列表 |
| POST | `/data-sources` | 创建数据源 |
| PUT | `/data-sources/:id` | 更新数据源 |
| DELETE | `/data-sources/:id` | 删除数据源 |
| POST | `/data-sources/:id/test` | 测试数据库连接 |
| GET | `/data-sources/:id/tables` | 获取表列表 |
| GET | `/data-sources/:id/fields` | 获取表字段信息 |

### 表映射管理
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/table-mappings` | 分页查询表映射 |
| POST | `/table-mappings` | 创建表映射 |
| PUT | `/table-mappings/:id` | 更新表映射 |
| DELETE | `/table-mappings/:id` | 删除表映射 |
| GET | `/table-mappings/data-source/:id` | 根据数据源查询表映射 |

### 字段映射管理
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/field-mappings` | 分页查询字段映射 |
| POST | `/field-mappings` | 创建字段映射 |
| PUT | `/field-mappings/:id` | 更新字段映射 |
| DELETE | `/field-mappings/:id` | 删除字段映射 |
| GET | `/field-mappings/table-mapping/:id` | 根据表映射查询字段映射 |

### LLM 配置管理
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/llm-configs` | 获取所有 LLM 配置 |
| GET | `/llm-configs/providers` | 获取支持的提供商信息 |
| POST | `/llm-configs` | 创建 LLM 配置 |
| PUT | `/llm-configs/:id` | 更新 LLM 配置 |
| DELETE | `/llm-configs/:id` | 删除 LLM 配置 |
| POST | `/llm-configs/:id/test` | 测试 LLM 连接 |

### 抽样任务管理
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/sampling-tasks` | 获取所有抽样任务 |
| POST | `/sampling-tasks` | 创建抽样任务 |
| GET | `/sampling-tasks/:id` | 获取任务详情 |
| DELETE | `/sampling-tasks/:id` | 删除任务 |
| POST | `/sampling-tasks/:id/execute` | 执行抽样任务 |
| PUT | `/sampling-tasks/:id/reexecute` | 重新执行任务 |
| GET | `/sampling-tasks/:id/export` | 导出结果为 Excel |
| POST | `/sampling-tasks/smart-parse` | 智能解析自然语言 |

## 项目结构

```
data-sampling-tool/
├── backend/                    # 后端服务
│   ├── config/                 # 配置管理
│   ├── controllers/            # HTTP 控制器
│   ├── models/                 # 数据模型
│   ├── repositories/           # 数据访问层
│   ├── services/               # 业务逻辑层
│   │   └── llm/                # LLM 提供商实现
│   ├── utils/                  # 工具函数
│   ├── main.go                 # 入口文件
│   ├── go.mod
│   └── go.sum
├── frontend/                   # 前端应用
│   ├── src/
│   │   ├── api/                # API 调用层
│   │   ├── contexts/           # React Context
│   │   ├── pages/              # 页面组件
│   │   ├── styles/             # 样式配置
│   │   └── types/              # TypeScript 类型
│   ├── index.html
│   ├── package.json
│   └── vite.config.ts
├── memory-bank/                # 项目文档
├── schema.sql                  # 数据库建表脚本
└── README.md
```
