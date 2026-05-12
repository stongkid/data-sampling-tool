package utils

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

	"data-sampling-tool/models"

	"github.com/glebarez/sqlite"
	_ "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// InitDB 初始化数据库
func InitDB() error {
	var err error

	// 使用 glebarez/sqlite 驱动（纯Go实现，不需要 CGO）
	DB, err = gorm.Open(sqlite.Open("data-sampling-tool.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		return err
	}

	// 自动迁移数据库表结构
	err = DB.AutoMigrate(
		&models.DataSource{},
		&models.TableMapping{},
		&models.FieldMapping{},
		&models.SamplingTask{},
		&models.TableSource{},
		&models.LLMConfig{},
	)
	if err != nil {
		return fmt.Errorf("数据库迁移失败: %v", err)
	}

	log.Printf("数据库初始化成功")
	return nil
}

// TestDatabaseConnection 测试数据库连接
func TestDatabaseConnection(dataSource *models.DataSource) error {
	var db *sql.DB
	var err error

	switch dataSource.DBType {
	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			dataSource.Username,
			dataSource.Password,
			dataSource.Host,
			dataSource.Port,
			dataSource.Database,
		)
		db, err = sql.Open("mysql", dsn)
		defer db.Close()

		if err != nil {
			return fmt.Errorf("MySQL连接失败: %v", err)
		}

		if err := db.Ping(); err != nil {
			return fmt.Errorf("数据库连接失败: %v", err)
		}

		return nil
	default:
		return fmt.Errorf("不支持的数据库类型: %s", dataSource.DBType)
	}
}

// GetDatabaseConnection 获取数据库连接
func GetDatabaseConnection(dataSource *models.DataSource) (*sql.DB, error) {
	var db *sql.DB
	var err error

	switch dataSource.DBType {
	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			dataSource.Username,
			dataSource.Password,
			dataSource.Host,
			dataSource.Port,
			dataSource.Database,
		)
		db, err = sql.Open("mysql", dsn)

		if err != nil {
			return nil, fmt.Errorf("MySQL连接失败: %v", err)
		}

		if err := db.Ping(); err != nil {
			return nil, fmt.Errorf("数据库连接失败: %v", err)
		}

		return db, nil
	default:
		return nil, fmt.Errorf("不支持的数据库类型: %s", dataSource.DBType)
	}
}

// GetDatabaseTables 获取数据库表列表（包含表名和注释）
func GetDatabaseTables(dataSource *models.DataSource) ([]models.TableInfo, error) {
	var tables []models.TableInfo

	// 根据数据库类型构建连接字符串
	var db *sql.DB
	var err error

	switch dataSource.DBType {
	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			dataSource.Username,
			dataSource.Password,
			dataSource.Host,
			dataSource.Port,
			dataSource.Database,
		)
		db, err = sql.Open("mysql", dsn)
		defer db.Close()

		if err != nil {
			return nil, fmt.Errorf("MySQL连接失败: %v", err)
		}

		// 使用 SHOW TABLE STATUS 获取表名和注释
		rows, err := db.Query("SHOW TABLE STATUS")
		if err != nil {
			return nil, fmt.Errorf("查询表列表失败: %v", err)
		}
		defer rows.Close()

		// 获取列信息
		columns, err := rows.Columns()
		if err != nil {
			return nil, fmt.Errorf("获取列信息失败: %v", err)
		}

		// 查找Name和Comment列的索引（MySQL返回的列名可能大小写不同）
		var nameIndex, commentIndex = -1, -1
		for i, col := range columns {
			colLower := strings.ToLower(col)
			if colLower == "name" {
				nameIndex = i
			} else if colLower == "comment" {
				commentIndex = i
			}
		}

		if nameIndex == -1 {
			log.Printf("可用的列: %v", columns)
			return nil, fmt.Errorf("未找到Name列")
		}

		for rows.Next() {
			// 创建与列数相同的扫描目标
			values := make([]interface{}, len(columns))
			valuePtrs := make([]interface{}, len(columns))
			for i := range values {
				valuePtrs[i] = &values[i]
			}

			if err := rows.Scan(valuePtrs...); err != nil {
				return nil, err
			}

			// 提取表名和注释（MySQL返回的值类型可能是[]byte或string）
			tableName := ""
			comment := ""

			if nameIndex >= 0 && values[nameIndex] != nil {
				switch v := values[nameIndex].(type) {
				case string:
					tableName = v
				case []byte:
					tableName = string(v)
				}
			}

			if commentIndex >= 0 && values[commentIndex] != nil {
				switch v := values[commentIndex].(type) {
				case string:
					comment = v
				case []byte:
					comment = string(v)
				}
			}

			tables = append(tables, models.TableInfo{
				TableName: tableName,
				Comment:   comment,
			})
		}

		if err = rows.Err(); err != nil {
			return nil, err
		}

		return tables, nil
	default:
		return nil, fmt.Errorf("不支持的数据库类型: %s", dataSource.DBType)
	}
}

// GetTableFields 获取表的字段信息（使用 SHOW FULL COLUMNS 获取字段注释）
func GetTableFields(dataSource *models.DataSource, tableName string) ([]models.FieldInfo, error) {
	var fields []models.FieldInfo

	// 根据数据库类型构建连接字符串
	var db *sql.DB
	var err error

	switch dataSource.DBType {
	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			dataSource.Username,
			dataSource.Password,
			dataSource.Host,
			dataSource.Port,
			dataSource.Database,
		)
		db, err = sql.Open("mysql", dsn)
		defer db.Close()

		if err != nil {
			return nil, fmt.Errorf("MySQL连接失败: %v", err)
		}

		// MySQL 获取字段列表（SHOW FULL COLUMNS 返回9列：Field, Type, Collation, Null, Key, Default, Extra, Privileges, Comment）
		rows, err := db.Query("SHOW FULL COLUMNS FROM " + tableName)
		if err != nil {
			return nil, fmt.Errorf("查询字段列表失败: %v", err)
		}
		defer rows.Close()

		// 获取列信息
		columns, err := rows.Columns()
		if err != nil {
			return nil, fmt.Errorf("获取列信息失败: %v", err)
		}

		// 查找 Field, Type, Null, Comment 列的索引
		var fieldIndex, typeIndex, nullIndex, commentIndex = -1, -1, -1, -1
		for i, col := range columns {
			colLower := strings.ToLower(col)
			if colLower == "field" {
				fieldIndex = i
			} else if colLower == "type" {
				typeIndex = i
			} else if colLower == "null" {
				nullIndex = i
			} else if colLower == "comment" {
				commentIndex = i
			}
		}

		if fieldIndex == -1 {
			log.Printf("可用的列: %v", columns)
			return nil, fmt.Errorf("未找到Field列")
		}

		for rows.Next() {
			// 创建与列数相同的扫描目标
			values := make([]interface{}, len(columns))
			valuePtrs := make([]interface{}, len(columns))
			for i := range values {
				valuePtrs[i] = &values[i]
			}

			if err := rows.Scan(valuePtrs...); err != nil {
				return nil, err
			}

			// 提取字段信息
			fieldName := ""
			fieldType := ""
			nullable := false
			comment := ""

			if fieldIndex >= 0 && values[fieldIndex] != nil {
				switch v := values[fieldIndex].(type) {
				case string:
					fieldName = v
				case []byte:
					fieldName = string(v)
				}
			}

			if typeIndex >= 0 && values[typeIndex] != nil {
				switch v := values[typeIndex].(type) {
				case string:
					fieldType = v
				case []byte:
					fieldType = string(v)
				}
			}

			if nullIndex >= 0 && values[nullIndex] != nil {
				switch v := values[nullIndex].(type) {
				case string:
					nullable = v == "YES"
				case []byte:
					nullable = string(v) == "YES"
				}
			}

			if commentIndex >= 0 && values[commentIndex] != nil {
				switch v := values[commentIndex].(type) {
				case string:
					comment = v
				case []byte:
					comment = string(v)
				}
			}

			fields = append(fields, models.FieldInfo{
				FieldName: fieldName,
				FieldType: fieldType,
				Nullable:  nullable,
				Comment:   comment,
			})
		}

		if err = rows.Err(); err != nil {
			return nil, err
		}

		return fields, nil
	default:
		return nil, fmt.Errorf("不支持的数据库类型: %s", dataSource.DBType)
	}
}
