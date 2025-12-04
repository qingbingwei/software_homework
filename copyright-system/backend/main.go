// 版权登记系统 - 后端主程序
// 基于Golang + Gin框架实现
package main

import (
	"copyright-system/handlers"
	"copyright-system/services"
	"log"
	"os"
	"path/filepath"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 获取当前工作目录
	workDir, err := os.Getwd()
	if err != nil {
		log.Fatal("获取工作目录失败:", err)
	}

	// 设置存储目录
	uploadDir := filepath.Join(workDir, "uploads")
	registeredDir := filepath.Join(workDir, "registered")

	// 创建登记系统实例
	registrationSystem := services.NewRegistrationSystem(uploadDir, registeredDir)

	// 创建处理器
	handler := handlers.NewHandler(registrationSystem)

	// 创建Gin引擎
	r := gin.Default()

	// 配置CORS
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:5173", "http://127.0.0.1:5173", "http://localhost:3000"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	r.Use(cors.New(config))

	// 设置静态文件服务
	r.Static("/images", registeredDir)

	// API路由
	api := r.Group("/api")
	{
		// 健康检查
		api.GET("/health", handler.HealthCheck)

		// 上传图片
		api.POST("/upload", handler.UploadImage)

		// 登记版权
		api.POST("/register", handler.RegisterCopyright)

		// 获取所有已登记作品
		api.GET("/paintings", handler.GetPaintings)

		// 图片访问
		api.GET("/image/:filename", handler.ServeImage)
	}

	// 启动服务器
	log.Println("版权登记系统后端启动，监听端口 8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}
