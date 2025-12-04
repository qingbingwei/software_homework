// Package models 定义了系统的数据模型
// 对应设计文档中的类图
package models

import (
	"time"
)

// User 用户类
// 对应设计文档中的 User 类
// 职责：作为系统的交互主体，用户负责发起版权登记流程
type User struct {
	Name        string `json:"name"`        // 姓名：用户的标识
	ContactInfo string `json:"contactInfo"` // 联系方式：用于接收通知和后续沟通
}

// Painting 绘画作品类
// 对应设计文档中的 Painting 类
// 职责：数据模型类，用于封装绘画作品的所有相关信息
type Painting struct {
	ID               string    `json:"id"`               // 作品ID
	Title            string    `json:"title"`            // 标题：作品的名称
	Author           string    `json:"author"`           // 作者：创作者信息
	RegistrationTime time.Time `json:"registrationTime"` // 登记时间：用户期望的登记日期
	WorkType         string    `json:"workType"`         // 作品类型：例如油画、素描、数字绘画等
	Resolution       string    `json:"resolution"`       // 分辨率：图像的尺寸，如 "1920x1080"
	FeatureValue     string    `json:"featureValue"`     // 特征值：由系统生成的唯一哈希指纹
	ImagePath        string    `json:"imagePath"`        // 图像路径：绘画作品的文件路径
	Width            int       `json:"width"`            // 图像宽度
	Height           int       `json:"height"`           // 图像高度
}

// CheckResolution 检查分辨率是否满足系统最低要求（800x600）
// 对应设计文档中 Painting 类的 checkResolution() 方法
func (p *Painting) CheckResolution() bool {
	return p.Width >= 800 && p.Height >= 600
}

// GetFeatureValue 获取该作品的特征值
// 对应设计文档中 Painting 类的 getFeatureValue() 方法
func (p *Painting) GetFeatureValue() string {
	return p.FeatureValue
}

// RegistrationStatus 登记状态枚举
type RegistrationStatus string

const (
	StatusPending  RegistrationStatus = "pending"  // 审核中
	StatusApproved RegistrationStatus = "approved" // 已批准
	StatusRejected RegistrationStatus = "rejected" // 已拒绝
)

// CopyrightRegistration 版权登记记录类
// 对应设计文档中的 CopyrightRegistration 类
// 职责：代表一次具体的版权登记申请，记录登记的状态和最终结果
type CopyrightRegistration struct {
	ID                 string             `json:"id"`                 // 登记记录ID
	PaintingID         string             `json:"paintingId"`         // 关联的绘画作品ID
	Status             RegistrationStatus `json:"status"`             // 状态：登记的当前状态
	RegistrationNumber string             `json:"registrationNumber"` // 登记号：成功登记后分配的唯一编号
	CreatedAt          time.Time          `json:"createdAt"`          // 创建时间
	Message            string             `json:"message"`            // 状态信息
}

// Submit 提交登记申请
// 对应设计文档中 CopyrightRegistration 类的 submit() 方法
func (c *CopyrightRegistration) Submit() {
	c.Status = StatusPending
}

// Approve 批准申请
// 对应设计文档中 CopyrightRegistration 类的 approve() 方法
func (c *CopyrightRegistration) Approve(registrationNumber string) {
	c.Status = StatusApproved
	c.RegistrationNumber = registrationNumber
}

// Reject 拒绝申请
// 对应设计文档中 CopyrightRegistration 类的 reject() 方法
func (c *CopyrightRegistration) Reject(message string) {
	c.Status = StatusRejected
	c.Message = message
}

// SimilarityResult 相似度比对结果
type SimilarityResult struct {
	IsDuplicate     bool      `json:"isDuplicate"`     // 是否重复
	SimilarPainting *Painting `json:"similarPainting"` // 最相似的作品
	SimilarityScore float64   `json:"similarityScore"` // 相似度分数 (0-1)
	HammingDistance int       `json:"hammingDistance"` // 汉明距离
}

// UploadResponse 上传响应
type UploadResponse struct {
	Success    bool   `json:"success"`
	Message    string `json:"message"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Resolution string `json:"resolution"`
	TempPath   string `json:"tempPath"`
}

// RegisterRequest 登记请求
type RegisterRequest struct {
	Title            string `json:"title"`
	Author           string `json:"author"`
	RegistrationTime string `json:"registrationTime"`
	WorkType         string `json:"workType"`
	TempPath         string `json:"tempPath"`
}

// RegisterResponse 登记响应
type RegisterResponse struct {
	Success            bool      `json:"success"`
	Message            string    `json:"message"`
	RegistrationNumber string    `json:"registrationNumber,omitempty"`
	SimilarPainting    *Painting `json:"similarPainting,omitempty"`
	SimilarityScore    float64   `json:"similarityScore,omitempty"`
	Painting           *Painting `json:"painting,omitempty"`
}
