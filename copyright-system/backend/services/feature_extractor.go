// Package services 实现业务逻辑服务
// 对应设计文档中的 FeatureExtractor 类
package services

import (
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"

	"github.com/corona10/goimagehash"
)

// FeatureExtractor 特征提取器
// 对应设计文档中的 FeatureExtractor 类
// 职责：一个专门的服务类，负责从图像数据中生成唯一的、可比对的特征值（哈希指纹）
type FeatureExtractor struct{}

// NewFeatureExtractor 创建特征提取器实例
func NewFeatureExtractor() *FeatureExtractor {
	return &FeatureExtractor{}
}

// GenerateFeature 生成图像特征值（使用pHash算法）
// 对应设计文档中 FeatureExtractor 类的 generateFeature(image) 方法
// 输入图像的二进制数据，输出一个字符串形式的特征值
func (f *FeatureExtractor) GenerateFeature(imagePath string) (string, *goimagehash.ImageHash, error) {
	file, err := os.Open(imagePath)
	if err != nil {
		return "", nil, err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return "", nil, err
	}

	// 使用Perceptual Hash (pHash) 算法提取图像特征
	hash, err := goimagehash.PerceptionHash(img)
	if err != nil {
		return "", nil, err
	}

	return hash.ToString(), hash, nil
}

// GenerateFeatureFromImage 从image.Image生成特征值
func (f *FeatureExtractor) GenerateFeatureFromImage(img image.Image) (string, *goimagehash.ImageHash, error) {
	hash, err := goimagehash.PerceptionHash(img)
	if err != nil {
		return "", nil, err
	}
	return hash.ToString(), hash, nil
}

// CalculateHammingDistance 计算两个哈希值之间的汉明距离
// 汉明距离越小，表示图像越相似
func (f *FeatureExtractor) CalculateHammingDistance(hash1, hash2 *goimagehash.ImageHash) (int, error) {
	return hash1.Distance(hash2)
}

// CalculateSimilarity 根据汉明距离计算相似度（0-1之间）
// 汉明距离为0表示完全相同，距离越大相似度越低
func (f *FeatureExtractor) CalculateSimilarity(distance int) float64 {
	// pHash 产生64位哈希，最大汉明距离为64
	maxDistance := 64.0
	similarity := 1.0 - float64(distance)/maxDistance
	if similarity < 0 {
		similarity = 0
	}
	return similarity
}
