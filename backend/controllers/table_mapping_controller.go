package controllers

import (
	"data-sampling-tool/models"
	"data-sampling-tool/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TableMappingController struct {
	service services.TableMappingService
}

func NewTableMappingController() *TableMappingController {
	return &TableMappingController{
		service: services.NewTableMappingService(),
	}
}

func (c *TableMappingController) Create(ctx *gin.Context) {
	var tableMapping models.TableMapping
	if err := ctx.ShouldBindJSON(&tableMapping); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	if err := c.service.Create(&tableMapping); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "创建表映射失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "创建成功",
		"data":    tableMapping,
	})
}

func (c *TableMappingController) Update(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的ID",
		})
		return
	}

	var tableMapping models.TableMapping
	if err := ctx.ShouldBindJSON(&tableMapping); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	tableMapping.ID = uint(id)

	if err := c.service.Update(&tableMapping); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "更新表映射失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "更新成功",
		"data":    tableMapping,
	})
}

func (c *TableMappingController) Delete(ctx *gin.Context) {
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
			"message": "删除表映射失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "删除成功",
	})
}

func (c *TableMappingController) DeleteByDataSourceID(ctx *gin.Context) {
	dataSourceID, err := strconv.ParseUint(ctx.Param("dataSourceId"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的数据源ID",
		})
		return
	}

	if err := c.service.DeleteByDataSourceID(uint(dataSourceID)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "批量删除表映射失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "批量删除成功",
	})
}

func (c *TableMappingController) FindByID(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的ID",
		})
		return
	}

	tableMapping, err := c.service.FindByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "查询表映射失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "查询成功",
		"data":    tableMapping,
	})
}

func (c *TableMappingController) FindByDataSourceID(ctx *gin.Context) {
	dataSourceID, err := strconv.ParseUint(ctx.Param("dataSourceId"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的数据源ID",
		})
		return
	}

	tableMappings, err := c.service.FindByDataSourceID(uint(dataSourceID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "查询表映射失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "查询成功",
		"data":    tableMappings,
	})
}

func (c *TableMappingController) FindAll(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	tableMappings, total, err := c.service.FindAll(page, pageSize)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "查询表映射失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":     200,
		"message":  "查询成功",
		"data":     tableMappings,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}
