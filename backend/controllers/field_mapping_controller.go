package controllers

import (
	"data-sampling-tool/models"
	"data-sampling-tool/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type FieldMappingController struct {
	service services.FieldMappingService
}

func NewFieldMappingController() *FieldMappingController {
	return &FieldMappingController{
		service: services.NewFieldMappingService(),
	}
}

func (c *FieldMappingController) Create(ctx *gin.Context) {
	var fieldMapping models.FieldMapping
	if err := ctx.ShouldBindJSON(&fieldMapping); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	if err := c.service.Create(&fieldMapping); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "创建字段映射失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "创建成功",
		"data":    fieldMapping,
	})
}

func (c *FieldMappingController) Update(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的ID",
		})
		return
	}

	var fieldMapping models.FieldMapping
	if err := ctx.ShouldBindJSON(&fieldMapping); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	fieldMapping.ID = uint(id)

	if err := c.service.Update(&fieldMapping); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "更新字段映射失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "更新成功",
		"data":    fieldMapping,
	})
}

func (c *FieldMappingController) Delete(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的ID",
		})
		return
	}

	if err := c.service.Delete(uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "删除字段映射失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "删除成功",
	})
}

func (c *FieldMappingController) FindByID(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的ID",
		})
		return
	}

	fieldMapping, err := c.service.FindByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "查询字段映射失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "查询成功",
		"data":    fieldMapping,
	})
}

func (c *FieldMappingController) FindByTableMappingID(ctx *gin.Context) {
	tableMappingID, err := strconv.ParseUint(ctx.Param("tableMappingId"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的表映射ID",
		})
		return
	}

	fieldMappings, err := c.service.FindByTableMappingID(uint(tableMappingID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "查询字段映射失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "查询成功",
		"data":    fieldMappings,
	})
}

func (c *FieldMappingController) FindAll(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	fieldMappings, total, err := c.service.FindAll(page, pageSize)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "查询字段映射失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":     200,
		"message":  "查询成功",
		"data":     fieldMappings,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}
