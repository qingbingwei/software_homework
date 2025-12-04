// Package services 实现业务逻辑服务
// 对应设计文档中的 PaintingDatabase 类
package services

import (
	"copyright-system/models"
	"sync"

	"github.com/corona10/goimagehash"
)

// PaintingDatabase 绘画数据库
// 对应设计文档中的 PaintingDatabase 类
// 职责：负责持久化存储所有已成功登记的绘画作品信息，并提供高效的数据检索服务
type PaintingDatabase struct {
	registeredPaintings map[string]*models.Painting       // 已登记作品列表
	paintingHashes      map[string]*goimagehash.ImageHash // 存储哈希值对象用于比对
	mu                  sync.RWMutex
	featureExtractor    *FeatureExtractor
}

// NewPaintingDatabase 创建绘画数据库实例
func NewPaintingDatabase() *PaintingDatabase {
	return &PaintingDatabase{
		registeredPaintings: make(map[string]*models.Painting),
		paintingHashes:      make(map[string]*goimagehash.ImageHash),
		featureExtractor:    NewFeatureExtractor(),
	}
}

// AddPainting 将一个新的绘画作品添加到数据库
// 对应设计文档中 PaintingDatabase 类的 addPainting(painting) 方法
func (db *PaintingDatabase) AddPainting(painting *models.Painting, hash *goimagehash.ImageHash) {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.registeredPaintings[painting.ID] = painting
	if hash != nil {
		db.paintingHashes[painting.ID] = hash
	}
}

// FindSimilarPainting 根据给定的特征值，在数据库中查找最相似的作品记录
// 对应设计文档中 PaintingDatabase 类的 findSimilarPainting(featureValue) 方法
// 返回最相似的作品、相似度分数和汉明距离
func (db *PaintingDatabase) FindSimilarPainting(hash *goimagehash.ImageHash) (*models.Painting, float64, int) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	var mostSimilarPainting *models.Painting
	var minDistance int = 65 // 初始化为大于最大汉明距离64
	var maxSimilarity float64 = 0

	for id, storedHash := range db.paintingHashes {
		distance, err := db.featureExtractor.CalculateHammingDistance(hash, storedHash)
		if err != nil {
			continue
		}

		if distance < minDistance {
			minDistance = distance
			mostSimilarPainting = db.registeredPaintings[id]
			maxSimilarity = db.featureExtractor.CalculateSimilarity(distance)
		}
	}

	return mostSimilarPainting, maxSimilarity, minDistance
}

// GetAllPaintings 获取所有已登记的作品
func (db *PaintingDatabase) GetAllPaintings() []*models.Painting {
	db.mu.RLock()
	defer db.mu.RUnlock()

	paintings := make([]*models.Painting, 0, len(db.registeredPaintings))
	for _, p := range db.registeredPaintings {
		paintings = append(paintings, p)
	}
	return paintings
}

// GetPaintingByID 根据ID获取作品
func (db *PaintingDatabase) GetPaintingByID(id string) *models.Painting {
	db.mu.RLock()
	defer db.mu.RUnlock()
	return db.registeredPaintings[id]
}

// Count 返回已登记作品数量
func (db *PaintingDatabase) Count() int {
	db.mu.RLock()
	defer db.mu.RUnlock()
	return len(db.registeredPaintings)
}
