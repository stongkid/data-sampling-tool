package config

import (
	"encoding/json"
	"log"
	"os"
)

type Config struct {
	ServerPort             string               `json:"server_port"`               // 服务器端口
	ProxyEnabled           bool                 `json:"proxy_enabled"`             // 是否启用代理
	HTTPProxy              string               `json:"http_proxy"`                // HTTP代理地址
	HTTPSProxy             string               `json:"https_proxy"`               // HTTPS代理地址
	CodeTableFieldMappings []FieldMappingConfig `json:"code_table_field_mappings"` // 码表字段映射（优先级列表）
}

// FieldMappingConfig 单个码表的字段映射配置
type FieldMappingConfig struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Level string `json:"level"`
}

var AppConfig *Config

func InitConfig() {
	AppConfig = &Config{
		ServerPort:   "8081",
		ProxyEnabled: false,
		HTTPProxy:    "",
		HTTPSProxy:   "",
		CodeTableFieldMappings: []FieldMappingConfig{
			{
				Code:  "code",
				Name:  "name",
				Level: "level",
			},
		},
	}

	// 尝试读取配置文件
	configFile := "config.json"
	if _, err := os.Stat(configFile); err == nil {
		file, err := os.Open(configFile)
		if err != nil {
			log.Printf("打开配置文件失败: %v，使用默认配置", err)
		} else {
			defer file.Close()
			decoder := json.NewDecoder(file)
			if err := decoder.Decode(AppConfig); err != nil {
				log.Printf("解析配置文件失败: %v，使用默认配置", err)
			} else {
				log.Printf("从配置文件加载配置成功")
			}
		}
	} else {
		log.Printf("配置文件不存在，使用默认配置")
	}

	// 环境变量可以覆盖配置文件
	if envPort := os.Getenv("SERVER_PORT"); envPort != "" {
		AppConfig.ServerPort = envPort
	}
	if envProxyEnabled := os.Getenv("PROXY_ENABLED"); envProxyEnabled != "" {
		AppConfig.ProxyEnabled = envProxyEnabled == "true" || envProxyEnabled == "1"
	}
	if envHTTPProxy := os.Getenv("HTTP_PROXY"); envHTTPProxy != "" {
		AppConfig.HTTPProxy = envHTTPProxy
	}
	if envHTTPSProxy := os.Getenv("HTTPS_PROXY"); envHTTPSProxy != "" {
		AppConfig.HTTPSProxy = envHTTPSProxy
	}

	log.Printf("配置加载成功: 端口=%s, 代理启用=%v, HTTP代理=%s, HTTPS代理=%s",
		AppConfig.ServerPort, AppConfig.ProxyEnabled, AppConfig.HTTPProxy, AppConfig.HTTPSProxy)
}
