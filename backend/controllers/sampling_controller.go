package controllers

import (
	"context"
	"data-sampling-tool/models"
	"data-sampling-tool/services"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// SamplingController 抽样任务控制器
type SamplingController struct {
	samplingService services.SamplingService
	llmService      services.LLMService
}

// NewSamplingController 创建抽样任务控制器实例
func NewSamplingController() *SamplingController {
	return &SamplingController{
		samplingService: services.NewSamplingService(),
		llmService:      services.NewLLMService(),
	}
}

// RegisterRoutes 注册路由
func (c *SamplingController) RegisterRoutes(router *gin.RouterGroup) {
	samplingGroup := router.Group("/sampling-tasks")
	{
		samplingGroup.POST("", c.CreateTask)              // 创建抽样任务
		samplingGroup.GET("", c.GetAllTasks)              // 获取所有抽样任务
		samplingGroup.GET("/:id", c.GetTaskByID)          // 获取指定抽样任务
		samplingGroup.DELETE("/:id", c.DeleteTask)        // 删除抽样任务
		samplingGroup.POST("/:id/execute", c.ExecuteTask) // 执行抽样任务
		samplingGroup.GET("/:id/export", c.ExportExcel)   // 导出Excel文件
	}
}

// CreateTask 创建抽样任务
// @Summary 创建抽样任务
// @Description 创建新的抽样任务
// @Tags 抽样任务
// @Accept json
// @Produce json
// @Param task body models.SamplingRequest true "抽样任务信息"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/sampling-tasks [post]
func (c *SamplingController) CreateTask(ctx *gin.Context) {
	var request models.SamplingRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请求参数错误: " + err.Error(),
			"data":    nil,
		})
		return
	}

	task, err := c.samplingService.CreateTask(&request)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "创建任务失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "创建成功",
		"data":    task,
	})
}

// GetAllTasks 获取所有抽样任务
// @Summary 获取所有抽样任务
// @Description 获取系统中所有的抽样任务
// @Tags 抽样任务
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/sampling-tasks [get]
func (c *SamplingController) GetAllTasks(ctx *gin.Context) {
	tasks, err := c.samplingService.GetAllTasks()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取任务列表失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    tasks,
	})
}

// GetTaskByID 获取指定抽样任务
// @Summary 获取指定抽样任务
// @Description 根据ID获取抽样任务详情
// @Tags 抽样任务
// @Produce json
// @Param id path int true "任务ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/sampling-tasks/{id} [get]
func (c *SamplingController) GetTaskByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的任务ID",
			"data":    nil,
		})
		return
	}

	task, err := c.samplingService.GetTaskByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "任务不存在",
			"data":    nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    task,
	})
}

// DeleteTask 删除抽样任务
// @Summary 删除抽样任务
// @Description 根据ID删除抽样任务
// @Tags 抽样任务
// @Produce json
// @Param id path int true "任务ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/sampling-tasks/{id} [delete]
func (c *SamplingController) DeleteTask(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的任务ID",
			"data":    nil,
		})
		return
	}

	err = c.samplingService.DeleteTask(uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "删除任务失败: " + err.Error(),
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

// ExecuteTask 执行抽样任务
// @Summary 执行抽样任务
// @Description 执行指定的抽样任务并返回结果
// @Tags 抽样任务
// @Produce json
// @Param id path int true "任务ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/sampling-tasks/{id}/execute [post]
func (c *SamplingController) ExecuteTask(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的任务ID",
			"data":    nil,
		})
		return
	}

	result, err := c.samplingService.ExecuteTask(uint(id))
	if err != nil {
		errorMsg := err.Error()
		if strings.Contains(errorMsg, "字段验证失败") {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": errorMsg,
				"data":    nil,
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "执行任务失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "执行成功",
		"data":    result,
	})
}

// ReExecuteTaskRequest 重新执行任务请求
type ReExecuteTaskRequest struct {
	CustomSQL string `json:"custom_sql" binding:"required"`
}

// ReExecuteTask 重新执行抽样任务
// @Summary 重新执行抽样任务
// @Description 使用新的SQL重新执行已完成或失败的抽样任务
// @Tags 抽样任务
// @Accept json
// @Produce json
// @Param id path int true "任务ID"
// @Param request body ReExecuteTaskRequest true "重新执行请求"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/sampling-tasks/{id}/reexecute [put]
func (c *SamplingController) ReExecuteTask(ctx *gin.Context) {
	log.Printf("========== 接收重新执行任务请求 ==========")

	// 1. 获取任务ID
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		log.Printf("无效的任务ID: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的任务ID",
			"data":    nil,
		})
		return
	}
	log.Printf("任务ID: %d", id)

	// 2. 解析请求体获取新的SQL
	var request ReExecuteTaskRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		log.Printf("请求参数解析失败: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请求参数错误: " + err.Error(),
			"data":    nil,
		})
		return
	}

	// 验证SQL不为空
	if request.CustomSQL == "" {
		log.Printf("SQL验证失败: SQL为空")
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "SQL不能为空",
			"data":    nil,
		})
		return
	}
	log.Printf("新SQL: %s", request.CustomSQL)

	// 3. 调用 service.ReExecuteTask
	result, err := c.samplingService.ReExecuteTask(uint(id), request.CustomSQL)
	if err != nil {
		log.Printf("重新执行任务失败: %v", err)
		// 判断是否是任务不存在
		if strings.Contains(err.Error(), "任务不存在") {
			ctx.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": err.Error(),
				"data":    nil,
			})
			return
		}
		// 判断是否是状态错误
		if strings.Contains(err.Error(), "任务状态不正确") {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": err.Error(),
				"data":    nil,
			})
			return
		}
		// 其他错误
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "重新执行任务失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	// 4. 返回结果
	log.Printf("重新执行任务成功")
	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "重新执行成功",
		"data":    result,
	})
}

// ExportExcel 导出Excel文件
// @Summary 导出Excel文件
// @Description 将抽样结果导出为Excel文件
// @Tags 抽样任务
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param id path int true "任务ID"
// @Success 200 {file} file "Excel文件"
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/sampling-tasks/{id}/export [get]
func (c *SamplingController) ExportExcel(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的任务ID",
			"data":    nil,
		})
		return
	}

	excelData, err := c.samplingService.ExportExcel(uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "导出Excel失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	// 设置响应头
	ctx.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=sampling_result_%d.xlsx", id))
	ctx.Header("Content-Length", fmt.Sprintf("%d", len(excelData)))

	// 返回Excel文件
	ctx.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", excelData)
}

// SmartParse 智能解析自然语言
// @Summary 智能解析自然语言
// @Description 使用LLM解析自然语言生成抽样配置
// @Tags 抽样任务
// @Accept json
// @Produce json
// @Param request body models.SmartParseRequest true "智能解析请求"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/sampling-tasks/smart-parse [post]
func (c *SamplingController) SmartParse(ctx *gin.Context) {
	var request models.SmartParseRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		log.Printf("智能解析请求参数错误: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请求参数错误: " + err.Error(),
			"data":    nil,
		})
		return
	}

	// 设置超时时间（增加到120秒以适应LLM响应时间）
	contextCtx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	result, err := c.llmService.SmartParse(contextCtx, &request)
	if err != nil {
		log.Printf("智能解析失败: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "智能解析失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	log.Printf("智能解析成功: 数据源ID=%d", result.DataSourceID)
	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "解析成功",
		"data":    result,
	})
}
