// Package handlers 实现HTTP处理器
package handlers

import (
	"copyright-system/models"
	"copyright-system/services"
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Handler HTTP处理器
type Handler struct {
	registrationSystem *services.RegistrationSystem
}

// NewHandler 创建处理器实例
func NewHandler(rs *services.RegistrationSystem) *Handler {
	return &Handler{
		registrationSystem: rs,
	}
}

// UploadImage 处理图片上传
// 对应用例流程中的"用户上传绘画"步骤
// 系统检查绘画分辨率（至少800*600）
func (h *Handler) UploadImage(c *gin.Context) {
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.UploadResponse{
			Success: false,
			Message: "请选择要上传的图片文件",
		})
		return
	}

	// 检查文件类型
	ext := filepath.Ext(file.Filename)
	allowedExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true}
	if !allowedExts[ext] {
		c.JSON(http.StatusBadRequest, models.UploadResponse{
			Success: false,
			Message: "不支持的图片格式，请上传 JPG、PNG 或 GIF 格式的图片",
		})
		return
	}

	// 生成临时文件路径
	tempPath := filepath.Join(h.registrationSystem.GetUploadDir(), uuid.New().String()+ext)

	// 保存文件
	if err := c.SaveUploadedFile(file, tempPath); err != nil {
		c.JSON(http.StatusInternalServerError, models.UploadResponse{
			Success: false,
			Message: fmt.Sprintf("文件保存失败: %v", err),
		})
		return
	}

	// 验证图像分辨率
	width, height, err := h.registrationSystem.ValidateImage(tempPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.UploadResponse{
			Success: false,
			Message: fmt.Sprintf("图像验证失败: %v", err),
		})
		return
	}

	// 检查分辨率是否满足要求（至少800x600）
	if width < 800 || height < 600 {
		c.JSON(http.StatusOK, models.UploadResponse{
			Success:    false,
			Message:    fmt.Sprintf("图像分辨率不满足要求，当前分辨率为 %dx%d，最低要求为 800x600", width, height),
			Width:      width,
			Height:     height,
			Resolution: fmt.Sprintf("%dx%d", width, height),
			TempPath:   tempPath,
		})
		return
	}

	c.JSON(http.StatusOK, models.UploadResponse{
		Success:    true,
		Message:    "图片上传成功，分辨率验证通过",
		Width:      width,
		Height:     height,
		Resolution: fmt.Sprintf("%dx%d", width, height),
		TempPath:   tempPath,
	})
}

// RegisterCopyright 处理版权登记
// 对应用例流程中的完整登记流程
// 包括：填写基本信息 -> 生成特征值 -> 比对 -> 登记/拒绝
func (h *Handler) RegisterCopyright(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.RegisterResponse{
			Success: false,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 验证必填字段
	if req.Title == "" {
		c.JSON(http.StatusBadRequest, models.RegisterResponse{
			Success: false,
			Message: "请填写作品标题",
		})
		return
	}
	if req.Author == "" {
		c.JSON(http.StatusBadRequest, models.RegisterResponse{
			Success: false,
			Message: "请填写作者姓名",
		})
		return
	}
	if req.TempPath == "" {
		c.JSON(http.StatusBadRequest, models.RegisterResponse{
			Success: false,
			Message: "请先上传图片",
		})
		return
	}

	// 调用登记系统进行登记
	response := h.registrationSystem.Register(&req)

	if response.Success {
		c.JSON(http.StatusOK, response)
	} else {
		c.JSON(http.StatusOK, response)
	}
}

// GetPaintings 获取所有已登记作品
func (h *Handler) GetPaintings(c *gin.Context) {
	paintings := h.registrationSystem.GetAllPaintings()
	c.JSON(http.StatusOK, gin.H{
		"success":   true,
		"paintings": paintings,
	})
}

// ServeImage 提供图片访问服务
func (h *Handler) ServeImage(c *gin.Context) {
	filename := c.Param("filename")
	imagePath := filepath.Join(h.registrationSystem.GetRegisteredDir(), filename)
	c.File(imagePath)
}

// HealthCheck 健康检查
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "版权登记系统运行正常",
	})
}
