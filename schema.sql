-- 企业数据抽样工具数据库表结构
-- 数据库类型：SQLite
-- 创建时间：2024-01-01

-- 删除已存在的表（如果存在）
DROP TABLE IF EXISTS field_mappings;
DROP TABLE IF EXISTS table_mappings;
DROP TABLE IF EXISTS data_sources;

-- 创建数据源表
CREATE TABLE data_sources (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(100) NOT NULL,
    db_type VARCHAR(20) NOT NULL,
    host VARCHAR(255) NOT NULL,
    port INTEGER NOT NULL,
    database VARCHAR(100) NOT NULL,
    username VARCHAR(100) NOT NULL,
    password VARCHAR(255) NOT NULL,
    created_at DATETIME NOT NULL DEFAULT (datetime('now', 'localtime')),
    updated_at DATETIME NOT NULL DEFAULT (datetime('now', 'localtime'))
);

-- 创建表映射表
CREATE TABLE table_mappings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    data_source_id INTEGER NOT NULL,
    table_name VARCHAR(255) NOT NULL,
    description TEXT,
    created_at DATETIME NOT NULL DEFAULT (datetime('now', 'localtime')),
    updated_at DATETIME NOT NULL DEFAULT (datetime('now', 'localtime')),
    FOREIGN KEY (data_source_id) REFERENCES data_sources(id) ON DELETE CASCADE
);

-- 创建字段映射表
CREATE TABLE field_mappings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    table_mapping_id INTEGER NOT NULL,
    field_name VARCHAR(255) NOT NULL,
    field_type VARCHAR(100),
    description TEXT,
    is_key_field BOOLEAN NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT (datetime('now', 'localtime')),
    updated_at DATETIME NOT NULL DEFAULT (datetime('now', 'localtime')),
    FOREIGN KEY (table_mapping_id) REFERENCES table_mappings(id) ON DELETE CASCADE
);

-- 创建索引
-- data_sources 表索引
CREATE INDEX idx_data_sources_name ON data_sources(name);
CREATE INDEX idx_data_sources_db_type ON data_sources(db_type);

-- table_mappings 表索引
CREATE INDEX idx_table_mappings_data_source_id ON table_mappings(data_source_id);
CREATE INDEX idx_table_mappings_table_name ON table_mappings(table_name);

-- field_mappings 表索引
CREATE INDEX idx_field_mappings_table_mapping_id ON field_mappings(table_mapping_id);
CREATE INDEX idx_field_mappings_field_name ON field_mappings(field_name);
CREATE INDEX idx_field_mappings_table_field ON field_mappings(table_mapping_id, field_name);

-- 插入示例数据（可选）
-- 示例数据源
INSERT INTO data_sources (name, db_type, host, port, database, username, password) VALUES
('测试数据库', 'mysql', '127.0.0.1', 3306, 'test_db', 'root', 'encrypted_password_here');

-- 示例表映射
INSERT INTO table_mappings (data_source_id, table_name, description) VALUES
(1, 'users', '用户表');

-- 示例字段映射
INSERT INTO field_mappings (table_mapping_id, field_name, field_type, description, is_key_field) VALUES
(1, 'user_id', 'int', '用户唯一标识', 1),
(1, 'user_name', 'varchar(255)', '用户名称', 0),
(1, 'user_email', 'varchar(255)', '用户邮箱', 0);

-- 查看表结构
.schema data_sources
.schema table_mappings
.schema field_mappings

-- 查看示例数据
SELECT * FROM data_sources;
SELECT * FROM table_mappings;
SELECT * FROM field_mappings;
