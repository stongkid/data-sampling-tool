package llm

import (
	"bytes"
	"context"
	"data-sampling-tool/config"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"
)

// BaseProvider 基础提供商实现（OpenAI兼容API）
type BaseProvider struct {
	Name            string
	DefaultEndpoint string
}

// Chat 发送聊天请求
func (p *BaseProvider) Chat(ctx context.Context, apiKey, endpoint string, request *ChatRequest) (*ChatResponse, error) {
	if endpoint == "" {
		endpoint = p.DefaultEndpoint
	}

	log.Printf("[%s] 发送请求到: %s, 模型: %s", p.Name, endpoint, request.Model)

	// 序列化请求
	jsonData, err := json.Marshal(request)
	if err != nil {
		log.Printf("[%s] 序列化请求失败: %v", p.Name, err)
		return nil, fmt.Errorf("序列化请求失败: %v", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("[%s] 创建请求失败: %v", p.Name, err)
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))

	// 创建HTTP客户端，支持代理
	client := &http.Client{
		Timeout: 60 * time.Second,
	}

	// 配置代理（仅在启用代理时）
	if config.AppConfig.ProxyEnabled && (config.AppConfig.HTTPProxy != "" || config.AppConfig.HTTPSProxy != "") {
		proxyURL := p.getProxyURL(endpoint)
		if proxyURL != nil {
			client.Transport = &http.Transport{
				Proxy: http.ProxyURL(proxyURL),
			}
			log.Printf("[%s] 使用代理: %s", p.Name, proxyURL.String())
		}
	}

	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[%s] 发送请求失败: %v", p.Name, err)
		return nil, fmt.Errorf("发送请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("[%s] 读取响应失败: %v", p.Name, err)
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK {
		log.Printf("[%s] API返回错误: %s, 响应: %s", p.Name, resp.Status, string(body))
		return nil, fmt.Errorf("API返回错误: %s, 响应: %s", resp.Status, string(body))
	}

	// 解析响应
	var chatResponse ChatResponse
	err = json.Unmarshal(body, &chatResponse)
	if err != nil {
		log.Printf("[%s] 解析响应失败: %v, 响应: %s", p.Name, err, string(body))
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}

	log.Printf("[%s] 请求成功, Token使用: Prompt=%d, Completion=%d, Total=%d",
		p.Name, chatResponse.Usage.PromptTokens, chatResponse.Usage.CompletionTokens, chatResponse.Usage.TotalTokens)

	return &chatResponse, nil
}

// GetDefaultEndpoint 获取默认端点
func (p *BaseProvider) GetDefaultEndpoint() string {
	return p.DefaultEndpoint
}

// GetName 获取提供商名称
func (p *BaseProvider) GetName() string {
	return p.Name
}

// getProxyURL 根据endpoint选择合适的代理
func (p *BaseProvider) getProxyURL(endpoint string) *url.URL {
	parsedURL, err := url.Parse(endpoint)
	if err != nil {
		log.Printf("[%s] 解析endpoint失败: %v", p.Name, err)
		return nil
	}

	var proxyStr string
	// 根据协议选择代理
	if parsedURL.Scheme == "https" && config.AppConfig.HTTPSProxy != "" {
		proxyStr = config.AppConfig.HTTPSProxy
	} else if parsedURL.Scheme == "http" && config.AppConfig.HTTPProxy != "" {
		proxyStr = config.AppConfig.HTTPProxy
	} else if config.AppConfig.HTTPProxy != "" {
		// 默认使用HTTP代理
		proxyStr = config.AppConfig.HTTPProxy
	}

	if proxyStr == "" {
		return nil
	}

	proxyURL, err := url.Parse(proxyStr)
	if err != nil {
		log.Printf("[%s] 解析代理URL失败: %v", p.Name, err)
		return nil
	}

	return proxyURL
}
