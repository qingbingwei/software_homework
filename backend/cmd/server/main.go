package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"software/backend/internal/handler"
	"software/backend/internal/repository"
	"software/backend/internal/service"
)

func main() {
	// 创建必要的目录
	uploadDir := "uploads"
	dataDir := "data"

	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatalf("创建上传目录失败: %v", err)
	}

	if err := os.MkdirAll(dataDir, 0755); err != nil {
		log.Fatalf("创建数据目录失败: %v", err)
	}

	// 初始化存储库
	dataFile := filepath.Join(dataDir, "artworks.json")
	repo, err := repository.NewInMemoryArtworkRepository(dataFile)
	if err != nil {
		log.Fatalf("初始化存储库失败: %v", err)
	}

	// 初始化服务
	artworkService := service.NewArtworkService(repo, uploadDir)

	// 初始化处理器
	artworkHandler := handler.NewArtworkHandler(artworkService)

	// 注册路由
	http.HandleFunc("/api/upload", artworkHandler.HandleUpload)
	http.HandleFunc("/api/register", artworkHandler.HandleRegister)
	http.HandleFunc("/api/artworks", artworkHandler.HandleGetArtworks)
	http.HandleFunc("/api/artwork", artworkHandler.HandleGetArtwork)

	// 静态文件服务（用于访问上传的图片）
	fs := http.FileServer(http.Dir(uploadDir))
	http.Handle("/uploads/", http.StripPrefix("/uploads/", fs))

	// 健康检查
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// 启动服务器
	port := "8080"
	fmt.Printf("服务器启动在端口 %s...\n", port)
	fmt.Printf("上传目录: %s\n", uploadDir)
	fmt.Printf("数据文件: %s\n", dataFile)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
