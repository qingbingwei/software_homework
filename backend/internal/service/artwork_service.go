package service

import (
	"encoding/base64"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"software/backend/internal/model"
	"software/backend/internal/repository"
	"software/backend/pkg/phash"
)

// ArtworkService 作品服务
type ArtworkService struct {
	repo                repository.ArtworkRepository
	uploadDir           string
	similarityThreshold float64 // 相似度阈值，超过此值认为是重复作品
}

// NewArtworkService 创建作品服务
func NewArtworkService(repo repository.ArtworkRepository, uploadDir string) *ArtworkService {
	return &ArtworkService{
		repo:                repo,
		uploadDir:           uploadDir,
		similarityThreshold: 90.0, // 默认阈值90%，可以根据需求调整
	}
}

// ProcessUpload 处理图片上传
func (s *ArtworkService) ProcessUpload(imageData string) (*model.UploadResponse, error) {
	// 解析Base64图片数据
	var data string
	if strings.Contains(imageData, ",") {
		parts := strings.SplitN(imageData, ",", 2)
		data = parts[1]
	} else {
		data = imageData
	}

	imgBytes, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return &model.UploadResponse{
			Success: false,
			Message: "图片数据解码失败",
		}, err
	}

	// 解析图片
	img, format, err := image.Decode(strings.NewReader(string(imgBytes)))
	if err != nil {
		return &model.UploadResponse{
			Success: false,
			Message: "图片格式不支持或文件损坏",
		}, err
	}

	// 获取图片尺寸
	width, height := phash.GetImageDimensions(img)

	// 检查分辨率
	meetsRequirement := phash.CheckResolution(width, height)

	// 计算哈希值
	hash := phash.CalculatePHash(img)

	// 保存图片文件
	timestamp := time.Now().UnixNano()
	filename := fmt.Sprintf("%d.%s", timestamp, format)
	imagePath := filepath.Join(s.uploadDir, filename)

	if err := os.WriteFile(imagePath, imgBytes, 0644); err != nil {
		return &model.UploadResponse{
			Success: false,
			Message: "图片保存失败",
		}, err
	}

	return &model.UploadResponse{
		Success:          true,
		Message:          "图片上传成功",
		ImagePath:        filename,
		Width:            width,
		Height:           height,
		Hash:             hash,
		MeetsRequirement: meetsRequirement,
	}, nil
}

// RegisterArtwork 登记版权
func (s *ArtworkService) RegisterArtwork(req *model.RegisterRequest) (*model.RegisterResponse, error) {
	// 首先检查是否有相似作品
	artworks, err := s.repo.FindAll()
	if err != nil {
		return &model.RegisterResponse{
			Success: false,
			Message: "查询已登记作品失败",
		}, err
	}

	// 查找最相似的作品
	var mostSimilar *model.Artwork
	highestSimilarity := 0.0

	for _, artwork := range artworks {
		similarity := phash.CalculateSimilarity(req.ImageHash, artwork.ImageHash)
		if similarity > highestSimilarity {
			highestSimilarity = similarity
			mostSimilar = artwork
		}
	}

	// 如果相似度超过阈值，拒绝登记
	if highestSimilarity >= s.similarityThreshold {
		return &model.RegisterResponse{
			Success:        false,
			Message:        fmt.Sprintf("登记失败：作品重复（相似度: %.0f%%）", highestSimilarity),
			SimilarArtwork: mostSimilar,
			Similarity:     highestSimilarity,
		}, nil
	}

	// 解析创作时间
	createdAt, err := time.Parse("2006-01-02", req.CreatedAt)
	if err != nil {
		return &model.RegisterResponse{
			Success: false,
			Message: "创作时间格式错误",
		}, err
	}

	// 生成登记编号
	now := time.Now()
	registrationID := fmt.Sprintf("CR-%s-%05d",
		now.Format("2006-01-02"),
		s.repo.GetNextID())

	// 创建作品记录
	artwork := &model.Artwork{
		RegistrationID: registrationID,
		Title:          req.Title,
		Author:         req.Author,
		CreatedAt:      createdAt,
		ArtworkType:    req.ArtworkType,
		Phone:          req.Phone,
		Description:    req.Description,
		ImagePath:      req.ImagePath,
		ImageHash:      req.ImageHash,
		Width:          req.Width,
		Height:         req.Height,
		RegisteredAt:   now,
	}

	// 保存到存储库
	if err := s.repo.Save(artwork); err != nil {
		return &model.RegisterResponse{
			Success: false,
			Message: "保存作品信息失败",
		}, err
	}

	return &model.RegisterResponse{
		Success:        true,
		Message:        "版权登记成功",
		RegistrationID: registrationID,
		Artwork:        artwork,
	}, nil
}

// GetAllArtworks 获取所有已登记作品
func (s *ArtworkService) GetAllArtworks() ([]*model.Artwork, error) {
	return s.repo.FindAll()
}

// GetArtworkByID 根据ID获取作品
func (s *ArtworkService) GetArtworkByID(id int) (*model.Artwork, error) {
	return s.repo.FindByID(id)
}
