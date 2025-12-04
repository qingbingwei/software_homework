// Package services 实现业务逻辑服务
// 对应设计文档中的 RegistrationSystem 类
package services

import (
	"copyright-system/models"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"time"

	"github.com/corona10/goimagehash"
	"github.com/google/uuid"
)

// SimilarityThreshold 相似度阈值，超过此阈值认为是重复作品
// 阈值设为0.9（即汉明距离小于等于6被认为是重复）
const SimilarityThreshold = 0.90

// RegistrationSystem 登记系统
// 对应设计文档中的 RegistrationSystem 类
// 职责：作为核心的业务逻辑处理者（控制器），协调其他组件完成整个版权登记流程
type RegistrationSystem struct {
	featureExtractor *FeatureExtractor
	paintingDB       *PaintingDatabase
	uploadDir        string
	registeredDir    string
}

// NewRegistrationSystem 创建登记系统实例
func NewRegistrationSystem(uploadDir, registeredDir string) *RegistrationSystem {
	// 确保目录存在
	os.MkdirAll(uploadDir, 0755)
	os.MkdirAll(registeredDir, 0755)

	return &RegistrationSystem{
		featureExtractor: NewFeatureExtractor(),
		paintingDB:       NewPaintingDatabase(),
		uploadDir:        uploadDir,
		registeredDir:    registeredDir,
	}
}

// ValidateImage 验证上传的图像
// 检查图像分辨率是否满足最低要求（800x600）
func (rs *RegistrationSystem) ValidateImage(imagePath string) (int, int, error) {
	file, err := os.Open(imagePath)
	if err != nil {
		return 0, 0, fmt.Errorf("无法打开图像文件: %v", err)
	}
	defer file.Close()

	img, _, err := image.DecodeConfig(file)
	if err != nil {
		return 0, 0, fmt.Errorf("无法解析图像: %v", err)
	}

	return img.Width, img.Height, nil
}

// Register 接收用户提交的绘画作品，并协调整个登记流程
// 对应设计文档中 RegistrationSystem 类的 register(painting) 方法
// 包括验证、特征提取、比对和最终决策
func (rs *RegistrationSystem) Register(req *models.RegisterRequest) *models.RegisterResponse {
	// 1. 创建绘画对象
	painting := &models.Painting{
		ID:        uuid.New().String(),
		Title:     req.Title,
		Author:    req.Author,
		WorkType:  req.WorkType,
		ImagePath: req.TempPath,
	}

	// 解析登记时间
	if req.RegistrationTime != "" {
		t, err := time.Parse("2006-01-02", req.RegistrationTime)
		if err == nil {
			painting.RegistrationTime = t
		} else {
			painting.RegistrationTime = time.Now()
		}
	} else {
		painting.RegistrationTime = time.Now()
	}

	// 2. 验证图像分辨率
	width, height, err := rs.ValidateImage(req.TempPath)
	if err != nil {
		return &models.RegisterResponse{
			Success: false,
			Message: fmt.Sprintf("图像验证失败: %v", err),
		}
	}

	painting.Width = width
	painting.Height = height
	painting.Resolution = fmt.Sprintf("%dx%d", width, height)

	// 检查分辨率是否满足要求
	if !painting.CheckResolution() {
		return &models.RegisterResponse{
			Success: false,
			Message: fmt.Sprintf("图像分辨率不满足要求，当前分辨率为 %s，最低要求为 800x600", painting.Resolution),
		}
	}

	// 3. 生成特征值（哈希指纹）
	featureValue, hash, err := rs.featureExtractor.GenerateFeature(req.TempPath)
	if err != nil {
		return &models.RegisterResponse{
			Success: false,
			Message: fmt.Sprintf("特征值生成失败: %v", err),
		}
	}
	painting.FeatureValue = featureValue

	// 4. 检查是否重复
	isDuplicate, similarPainting, similarity, _ := rs.IsDuplicate(hash)

	if isDuplicate {
		// 拒绝登记，返回相似作品信息
		return &models.RegisterResponse{
			Success:         false,
			Message:         fmt.Sprintf("检测到重复作品，相似度为 %.2f%%", similarity*100),
			SimilarPainting: similarPainting,
			SimilarityScore: similarity,
		}
	}

	// 5. 登记成功，移动文件到正式目录
	newPath := filepath.Join(rs.registeredDir, painting.ID+filepath.Ext(req.TempPath))
	if err := os.Rename(req.TempPath, newPath); err != nil {
		// 如果移动失败，尝试复制
		if err := copyFile(req.TempPath, newPath); err != nil {
			return &models.RegisterResponse{
				Success: false,
				Message: fmt.Sprintf("保存文件失败: %v", err),
			}
		}
		os.Remove(req.TempPath)
	}
	painting.ImagePath = newPath

	// 6. 保存到数据库
	rs.paintingDB.AddPainting(painting, hash)

	// 7. 生成登记号
	registrationNumber := fmt.Sprintf("CR-%s-%d", time.Now().Format("20060102"), rs.paintingDB.Count())

	return &models.RegisterResponse{
		Success:            true,
		Message:            "版权登记成功",
		RegistrationNumber: registrationNumber,
		Painting:           painting,
	}
}

// IsDuplicate 判断作品是否与数据库中已有作品重复
// 对应设计文档中 RegistrationSystem 类的 isDuplicate(painting) 方法
func (rs *RegistrationSystem) IsDuplicate(hash *goimagehash.ImageHash) (bool, *models.Painting, float64, int) {
	similarPainting, similarity, distance := rs.paintingDB.FindSimilarPainting(hash)

	if similarPainting != nil && similarity >= SimilarityThreshold {
		return true, similarPainting, similarity, distance
	}

	return false, similarPainting, similarity, distance
}

// GetUploadDir 获取上传目录
func (rs *RegistrationSystem) GetUploadDir() string {
	return rs.uploadDir
}

// GetRegisteredDir 获取已登记目录
func (rs *RegistrationSystem) GetRegisteredDir() string {
	return rs.registeredDir
}

// GetAllPaintings 获取所有已登记作品
func (rs *RegistrationSystem) GetAllPaintings() []*models.Painting {
	return rs.paintingDB.GetAllPaintings()
}

// copyFile 复制文件
func copyFile(src, dst string) error {
	input, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, input, 0644)
}
