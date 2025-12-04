package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"software/backend/internal/model"
)

// ArtworkRepository 作品存储接口
type ArtworkRepository interface {
	Save(artwork *model.Artwork) error
	FindAll() ([]*model.Artwork, error)
	FindByID(id int) (*model.Artwork, error)
	GetNextID() int
}

// InMemoryArtworkRepository 基于内存和JSON文件的作品存储实现
type InMemoryArtworkRepository struct {
	artworks []*model.Artwork
	mu       sync.RWMutex
	filePath string
}

// NewInMemoryArtworkRepository 创建新的内存存储库
func NewInMemoryArtworkRepository(filePath string) (*InMemoryArtworkRepository, error) {
	repo := &InMemoryArtworkRepository{
		artworks: make([]*model.Artwork, 0),
		filePath: filePath,
	}

	// 如果文件存在，加载数据
	if _, err := os.Stat(filePath); err == nil {
		if err := repo.loadFromFile(); err != nil {
			return nil, fmt.Errorf("加载数据文件失败: %w", err)
		}
	}

	return repo, nil
}

// Save 保存作品
func (r *InMemoryArtworkRepository) Save(artwork *model.Artwork) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// 如果ID为0，分配新ID
	if artwork.ID == 0 {
		artwork.ID = r.getNextIDUnsafe()
	}

	r.artworks = append(r.artworks, artwork)

	// 持久化到文件
	return r.saveToFileUnsafe()
}

// FindAll 查找所有作品
func (r *InMemoryArtworkRepository) FindAll() ([]*model.Artwork, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// 返回副本以防止外部修改
	result := make([]*model.Artwork, len(r.artworks))
	copy(result, r.artworks)

	return result, nil
}

// FindByID 根据ID查找作品
func (r *InMemoryArtworkRepository) FindByID(id int) (*model.Artwork, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, artwork := range r.artworks {
		if artwork.ID == id {
			return artwork, nil
		}
	}

	return nil, fmt.Errorf("未找到ID为 %d 的作品", id)
}

// GetNextID 获取下一个可用ID
func (r *InMemoryArtworkRepository) GetNextID() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.getNextIDUnsafe()
}

// getNextIDUnsafe 获取下一个ID（不加锁，内部使用）
func (r *InMemoryArtworkRepository) getNextIDUnsafe() int {
	if len(r.artworks) == 0 {
		return 1
	}

	maxID := 0
	for _, artwork := range r.artworks {
		if artwork.ID > maxID {
			maxID = artwork.ID
		}
	}

	return maxID + 1
}

// loadFromFile 从文件加载数据
func (r *InMemoryArtworkRepository) loadFromFile() error {
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		return err
	}

	var artworks []*model.Artwork
	if err := json.Unmarshal(data, &artworks); err != nil {
		return err
	}

	r.artworks = artworks
	return nil
}

// saveToFileUnsafe 保存数据到文件（不加锁，内部使用）
func (r *InMemoryArtworkRepository) saveToFileUnsafe() error {
	data, err := json.MarshalIndent(r.artworks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(r.filePath, data, 0644)
}
