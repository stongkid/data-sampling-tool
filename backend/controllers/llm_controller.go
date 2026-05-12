package controllers

import (
	"data-sampling-tool/models"
	"data-sampling-tool/services"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// LLMController LLM控制器
type LLMController struct {
	llmService services.LLMService
}

// NewLLMController 创建LLM控制器实例
func NewLLMController() *LLMController {
	return &LLMController{
		llmService: services.NewLLMService(),
	}
}

// RegisterRoutes 注册路由
func (c *LLMController) RegisterRoutes(router *gin.RouterGroup) {
	llmGroup := router.Group("/llm-configs")
	{
		llmGroup.GET("", c.GetAllConfigs)
		llmGroup.GET("/providers", c.GetProviderInfo)
		llmGroup.GET("/:id", c.GetConfigByID)
		llmGroup.POST("", c.CreateConfig)
		llmGroup.PUT("/:id", c.UpdateConfig)
		llmGroup.DELETE("/:id", c.DeleteConfig)
		llmGroup.POST("/:id/test", c.TestConfig)
	}
}

// GetAllConfigs 获取所有LLM配置
func (c *LLMController) GetAllConfigs(ctx *gin.Context) {
	configs, err := c.llmService.GetAllConfigs()
	if err != nil {
		log.Printf("获取LLM配置列表失败: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取配置列表失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	// 脱敏处理API Key
	for i := range configs {
		if len(configs[i].APIKey) > 8 {
			configs[i].APIKey = configs[i].APIKey[:4] + "****" + configs[i].APIKey[len(configs[i].APIKey)-4:]
		} else if len(configs[i].APIKey) > 0 {
			configs[i].APIKey = "****"
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    configs,
	})
}

// GetConfigByID 获取指定LLM配置
func (c *LLMController) GetConfigByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的配置ID",
			"data":    nil,
		})
		return
	}

	config, err := c.llmService.GetConfigByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "配置不存在",
			"data":    nil,
		})
		return
	}

	// 脱敏处理API Key
	if len(config.APIKey) > 8 {
		config.APIKey = config.APIKey[:4] + "****" + config.APIKey[len(config.APIKey)-4:]
	} else if len(config.APIKey) > 0 {
		config.APIKey = "****"
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    config,
	})
}

// CreateConfig 创建LLM配置
func (c *LLMController) CreateConfig(ctx *gin.Context) {
	var request models.LLMConfigRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		log.Printf("请求参数错误: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请求参数错误: " + err.Error(),
			"data":    nil,
		})
		return
	}

	config, err := c.llmService.CreateConfig(&request)
	if err != nil {
		log.Printf("创建LLM配置失败: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "创建配置失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "创建成功",
		"data":    config,
	})
}

// UpdateConfig 更新LLM配置
func (c *LLMController) UpdateConfig(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的配置ID",
			"data":    nil,
		})
		return
	}

	var request models.LLMConfigRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		log.Printf("请求参数错误: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请求参数错误: " + err.Error(),
			"data":    nil,
		})
		return
	}

	config, err := c.llmService.UpdateConfig(uint(id), &request)
	if err != nil {
		log.Printf("更新LLM配置失败: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "更新配置失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "更新成功",
		"data":    config,
	})
}

// DeleteConfig 删除LLM配置
func (c *LLMController) DeleteConfig(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的配置ID",
			"data":    nil,
		})
		return
	}

	err = c.llmService.DeleteConfig(uint(id))
	if err != nil {
		log.Printf("删除LLM配置失败: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "删除配置失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "删除成功",
		"data":    nil,
	})
}

// TestConfig 测试LLM配置
func (c *LLMController) TestConfig(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的配置ID",
			"data":    nil,
		})
		return
	}

	err = c.llmService.TestConfig(uint(id))
	if err != nil {
		log.Printf("测试LLM配置失败: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "连接测试失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "连接测试成功",
		"data":    nil,
	})
}

// GetProviderInfo 获取提供商信息
func (c *LLMController) GetProviderInfo(ctx *gin.Context) {
	providers := c.llmService.GetProviderInfo()
	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    providers,
	})
}
