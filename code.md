我们要使用 Vibe Coding 的开发方式，构建一个【企业数据抽样工具】。

### 1. 项目背景与目标
这是一个用于新功能跑批验证和数据质量测试的提数工具。
核心痛点：数据源不固定（MySQL/PostgreSQL 等）、表字段不固定、筛选规则每次都变。
解决方案：开发一个前后端分离的 Web 应用，用户在界面上动态配置数据源、映射字段、构建筛选规则并执行随机抽样。

### 2. 技术栈选型
请使用以下主流技术栈：
- **后端框架**：Go (Golang) + Gin (Web框架) + GORM (ORM库)
- **前端框架**：React 18 + TypeScript + Vite + Ant Design (UI组件库)
- **数据库**：SQLite (用于存储工具自身的配置信息，如数据源连接、映射模板)
- **数据处理**：后端实现随机抽样逻辑，支持多种数据库方言。

### 3. 架构设计要求
- 前后端完全分离，通过 RESTful API 交互。
- 后端需要支持 CORS 跨域请求。
- 考虑到我是 Java 开发者，后端代码结构请参考类似 Java 的分层架构（Controller, Service, Repository/DAO），方便我理解。

### 4. 核心功能规划
1. **数据源管理**：界面支持增删改查数据源，点击“测试连接”验证连通性。
2. **映射模板配置**：选择数据源和表，自动读取表字段，将实际字段映射到标准字段，并保存。
3. **抽样任务执行**：选择数据源和模板 -> 根据映射动态生成筛选表单 -> 设置抽样数量 -> 执行抽样 -> 预览结果并下载 Excel。

### 5. 你的任务（Vibe Coding 流程）

请严格按照 Vibe Coding 的标准流程，执行**项目初始化与文档生成**：

**第一步：生成记忆库文档**
请在项目根目录创建 `memory-bank/` 文件夹，并生成以下文档：
- `prd.md`：基于上述背景整理的详细产品需求文档。
- `tech-stack.md`：详细说明 Go 和 React TS 的技术栈细节。
- `architecture.md`：描述前后端分离架构，并定义好 API 接口规范。
- `implementation-plan.md`：生成详细的实施计划，步骤要小而具体，例如：
  - 第1步：初始化 Go 后端项目，设计 SQLite 表结构，跑通“Hello World”接口。
  - 第2步：初始化 React 前端项目，引入 Ant Design，跑通登录页/主页。
  - 第3步：后端实现“数据源管理”的 CRUD 接口。
  - ...

**第二步：初始化项目骨架**
请生成必要的项目结构文件（可以先留空或写注释）：
1. **后端**：
   - `main.go`：入口文件。
   - `go.mod`：依赖管理。
   - 目录结构建议：`controllers`, `services`, `models`, `config`。
2. **前端**：
   - 使用 Vite 创建 React TypeScript 项目的基础配置文件（`package.json`, `vite.config.ts`, `tsconfig.json`）。
   - 目录结构建议：`src/api`, `src/pages`, `src/components`。
3. **数据库**：
   - 提供建表 SQL（保存为 `schema.sql`）：`data_sources` 表，`field_mappings` 表。

**约束条件：**
- 请一步步执行，不要一次性写完所有代码。
- Go 代码请遵循 Go 的规范（如错误处理）。
- 完成后，请更新 `memory-bank/progress.md` 告诉我完成了什么，以及我该如何验证（如运行 `go run main.go` 和 `npm run dev`）。

请开始执行。
