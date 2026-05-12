package main

import (
	"log"

	"data-sampling-tool/config"
	"data-sampling-tool/controllers"
	"data-sampling-tool/utils"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	config.InitConfig()

	if err := utils.InitDB(); err != nil {
		log.Fatal("数据库初始化失败:", err)
	}

	log.Println("数据库迁移成功")

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	r.GET("/api/v1/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"code":    200,
			"message": "success",
			"data":    "服务运行正常",
		})
	})

	dataSourceController := controllers.NewDataSourceController()
	tableMappingController := controllers.NewTableMappingController()
	fieldMappingController := controllers.NewFieldMappingController()
	samplingController := controllers.NewSamplingController()
	llmController := controllers.NewLLMController()
	
	api := r.Group("/api/v1")
	{
		dataSources := api.Group("/data-sources")
		{
			dataSources.GET("", dataSourceController.GetList)
			dataSources.GET("/:id", dataSourceController.GetByID)
			dataSources.POST("", dataSourceController.Create)
			dataSources.PUT("/:id", dataSourceController.Update)
			dataSources.DELETE("/:id", dataSourceController.Delete)
			dataSources.POST("/:id/test", dataSourceController.TestConnection)
			dataSources.GET("/:id/tables", dataSourceController.GetTables)
			dataSources.GET("/:id/fields", dataSourceController.GetTableFields)
		}

		tableMappings := api.Group("/table-mappings")
		{
			tableMappings.GET("", tableMappingController.FindAll)
			tableMappings.GET("/:id", tableMappingController.FindByID)
			tableMappings.POST("", tableMappingController.Create)
			tableMappings.PUT("/:id", tableMappingController.Update)
			tableMappings.DELETE("/:id", tableMappingController.Delete)
			tableMappings.DELETE("/data-source/:dataSourceId", tableMappingController.DeleteByDataSourceID)
			tableMappings.GET("/data-source/:dataSourceId", tableMappingController.FindByDataSourceID)
		}

		fieldMappings := api.Group("/field-mappings")
		{
			fieldMappings.GET("", fieldMappingController.FindAll)
			fieldMappings.GET("/:id", fieldMappingController.FindByID)
			fieldMappings.POST("", fieldMappingController.Create)
			fieldMappings.PUT("/:id", fieldMappingController.Update)
			fieldMappings.DELETE("/:id", fieldMappingController.Delete)
			fieldMappings.GET("/table-mapping/:tableMappingId", fieldMappingController.FindByTableMappingID)
		}

		samplingTasks := api.Group("/sampling-tasks")
		{
			samplingTasks.POST("", samplingController.CreateTask)
			samplingTasks.GET("", samplingController.GetAllTasks)
			samplingTasks.GET("/:id", samplingController.GetTaskByID)
			samplingTasks.DELETE("/:id", samplingController.DeleteTask)
			samplingTasks.POST("/:id/execute", samplingController.ExecuteTask)
			samplingTasks.PUT("/:id/reexecute", samplingController.ReExecuteTask)
			samplingTasks.GET("/:id/export", samplingController.ExportExcel)
			samplingTasks.POST("/smart-parse", samplingController.SmartParse)
		}

		llmController.RegisterRoutes(api)
	}

	log.Printf("服务器启动在端口 %s", config.AppConfig.ServerPort)
	r.Run(":" + config.AppConfig.ServerPort)
}
