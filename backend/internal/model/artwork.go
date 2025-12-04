package model

import (
	"time"
)

// Artwork 绘画作品模型
type Artwork struct {
	ID             int       `json:"id"`
	RegistrationID string    `json:"registrationId"` // 登记编号，格式：CR-YYYY-MM-DD-序号
	Title          string    `json:"title"`          // 作品标题
	Author         string    `json:"author"`         // 作者姓名
	CreatedAt      time.Time `json:"createdAt"`      // 创作时间
	ArtworkType    string    `json:"artworkType"`    // 作品类型（水彩画、油画等）
	Phone          string    `json:"phone"`          // 联系电话
	Description    string    `json:"description"`    // 作品描述
	ImagePath      string    `json:"imagePath"`      // 图像存储路径
	ImageHash      string    `json:"imageHash"`      // 图像特征哈希值（pHash）
	Width          int       `json:"width"`          // 图像宽度
	Height         int       `json:"height"`         // 图像高度
	RegisteredAt   time.Time `json:"registeredAt"`   // 登记时间
}

// UploadRequest 图片上传请求
type UploadRequest struct {
	ImageData string `json:"imageData"` // Base64编码的图片数据
}

// UploadResponse 图片上传响应
type UploadResponse struct {
	Success          bool   `json:"success"`
	Message          string `json:"message"`
	ImagePath        string `json:"imagePath,omitempty"`
	Width            int    `json:"width,omitempty"`
	Height           int    `json:"height,omitempty"`
	Hash             string `json:"hash,omitempty"`
	MeetsRequirement bool   `json:"meetsRequirement"` // 是否满足分辨率要求
}

// RegisterRequest 版权登记请求
type RegisterRequest struct {
	Title       string `json:"title"`
	Author      string `json:"author"`
	CreatedAt   string `json:"createdAt"`
	ArtworkType string `json:"artworkType"`
	Phone       string `json:"phone"`
	Description string `json:"description"`
	ImagePath   string `json:"imagePath"`
	ImageHash   string `json:"imageHash"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
}

// RegisterResponse 版权登记响应
type RegisterResponse struct {
	Success        bool     `json:"success"`
	Message        string   `json:"message"`
	RegistrationID string   `json:"registrationId,omitempty"`
	Artwork        *Artwork `json:"artwork,omitempty"`
	SimilarArtwork *Artwork `json:"similarArtwork,omitempty"` // 相似作品
	Similarity     float64  `json:"similarity,omitempty"`     // 相似度百分比
}
