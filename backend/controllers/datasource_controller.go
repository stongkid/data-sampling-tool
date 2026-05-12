package controllers

import (
	"log"
	"net/http"
	"strconv"

	"data-sampling-tool/models"
	"data-sampling-tool/services"

	"github.com/gin-gonic/gin"
)

type DataSourceController struct {
	service services.DataSourceService
}

func NewDataSourceController() *DataSourceController {
	return &DataSourceController{
		service: services.NewDataSourceService(),
	}
}

func (c *DataSourceController) GetList(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "10"))

	dataSources, total, err := c.service.FindAll(page, pageSize)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取数据源列表失败",
			"data":    nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data": gin.H{
			"list":     dataSources,
			"total":    total,
			"page":     page,
			"pageSize": pageSize,
		},
	})
}

func (c *DataSourceController) GetByID(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的ID",
			"data":    nil,
		})
		return
	}

	dataSource, err := c.service.FindByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "数据源不存在",
			"data":    nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    dataSource,
	})
}

func (c *DataSourceController) Create(ctx *gin.Context) {
	var reqDataSource models.DataSource
	if err := ctx.ShouldBindJSON(&reqDataSource); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"data":    nil,
		})
		return
	}

	if err := c.service.Create(&reqDataSource); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "创建数据源失败",
			"data":    nil,
		})
		return
	}

	// 自动获取表列表信息
	tables, err := c.service.GetTables(&reqDataSource)
	if err != nil {
		log.Printf("自动获取表列表失败: %v", err)
	} else {
		log.Printf("成功自动获取表列表，共%d个表", len(tables))
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "创建成功",
		"data":    reqDataSource,
	})
}

func (c *DataSourceController) Update(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的ID",
			"data":    nil,
		})
		return
	}

	var dataSource models.DataSource
	if err := ctx.ShouldBindJSON(&dataSource); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"data":    nil,
		})
		return
	}

	dataSource.ID = uint(id)
	if err := c.service.Update(&dataSource); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "更新数据源失败",
			"data":    nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "更新成功",
		"data":    dataSource,
	})
}

func (c *DataSourceController) Delete(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的ID",
			"data":    nil,
		})
		return
	}

	if err := c.service.Delete(uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "删除数据源失败",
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

func (c *DataSourceController) TestConnection(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的ID",
			"data":    nil,
		})
		return
	}

	dataSource, err := c.service.FindByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "数据源不存在",
			"data":    nil,
		})
		return
	}

	err = c.service.TestConnection(dataSource)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "连接失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "连接成功",
		"data": gin.H{
			"success": true,
			"message": "数据库连接正常",
		},
	})
}

// GetTables 获取数据源的表列表
func (c *DataSourceController) GetTables(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的ID",
			"data":    nil,
		})
		return
	}

	dataSource, err := c.service.FindByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "数据源不存在",
			"data":    nil,
		})
		return
	}

	tables, err := c.service.GetTables(dataSource)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取表列表失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    tables,
	})
}

// GetTableFields 获取表的字段信息
func (c *DataSourceController) GetTableFields(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的ID",
			"data":    nil,
		})
		return
	}

	tableName := ctx.Query("tableName")
	if tableName == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "表名不能为空",
			"data":    nil,
		})
		return
	}

	dataSource, err := c.service.FindByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "数据源不存在",
			"data":    nil,
		})
		return
	}

	fields, err := c.service.GetFields(dataSource, tableName)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取字段信息失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    fields,
	})
}
