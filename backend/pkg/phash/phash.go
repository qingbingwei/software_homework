package phash

import (
	"image"
	"image/color"
	"math"

	"github.com/nfnt/resize"
)

// CalculatePHash 计算图像的感知哈希值（Perceptual Hash）
func CalculatePHash(img image.Image) string {
	// 步骤1：缩放图像到32x32
	resized := resize.Resize(32, 32, img, resize.Lanczos3)

	// 步骤2：转换为灰度图
	gray := convertToGrayscale(resized)

	// 步骤3：计算DCT（离散余弦变换）
	dct := computeDCT(gray, 32)

	// 步骤4：提取左上角8x8区域（去除DC系数）
	dctLowFreq := extractLowFreq(dct, 8)

	// 步骤5：计算平均值
	avg := computeAverage(dctLowFreq)

	// 步骤6：生成哈希值（大于平均值为1，否则为0）
	hash := generateHash(dctLowFreq, avg)

	return hash
}

// HammingDistance 计算两个哈希值的汉明距离
func HammingDistance(hash1, hash2 string) int {
	if len(hash1) != len(hash2) {
		return -1
	}

	distance := 0
	for i := 0; i < len(hash1); i++ {
		if hash1[i] != hash2[i] {
			distance++
		}
	}
	return distance
}

// CalculateSimilarity 计算相似度百分比（基于汉明距离）
func CalculateSimilarity(hash1, hash2 string) float64 {
	distance := HammingDistance(hash1, hash2)
	if distance < 0 {
		return 0
	}

	// 相似度 = (1 - 汉明距离/总位数) * 100
	maxDistance := float64(len(hash1))
	similarity := (1 - float64(distance)/maxDistance) * 100
	return similarity
}

// convertToGrayscale 将图像转换为灰度图
func convertToGrayscale(img image.Image) [][]float64 {
	bounds := img.Bounds()
	width, height := bounds.Max.X, bounds.Max.Y

	gray := make([][]float64, height)
	for y := 0; y < height; y++ {
		gray[y] = make([]float64, width)
		for x := 0; x < width; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			// 使用标准灰度转换公式
			grayValue := 0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)
			gray[y][x] = grayValue / 65535.0 * 255.0
		}
	}
	return gray
}

// computeDCT 计算离散余弦变换
func computeDCT(pixels [][]float64, size int) [][]float64 {
	dct := make([][]float64, size)
	for i := range dct {
		dct[i] = make([]float64, size)
	}

	for u := 0; u < size; u++ {
		for v := 0; v < size; v++ {
			sum := 0.0
			for x := 0; x < size; x++ {
				for y := 0; y < size; y++ {
					sum += pixels[x][y] *
						math.Cos((2*float64(x)+1)*float64(u)*math.Pi/(2*float64(size))) *
						math.Cos((2*float64(y)+1)*float64(v)*math.Pi/(2*float64(size)))
				}
			}

			cu := 1.0
			if u == 0 {
				cu = 1.0 / math.Sqrt(2)
			}
			cv := 1.0
			if v == 0 {
				cv = 1.0 / math.Sqrt(2)
			}

			dct[u][v] = 0.25 * cu * cv * sum
		}
	}

	return dct
}

// extractLowFreq 提取DCT的低频部分（左上角区域）
func extractLowFreq(dct [][]float64, size int) [][]float64 {
	lowFreq := make([][]float64, size)
	for i := 0; i < size; i++ {
		lowFreq[i] = make([]float64, size)
		for j := 0; j < size; j++ {
			lowFreq[i][j] = dct[i][j]
		}
	}
	return lowFreq
}

// computeAverage 计算矩阵平均值（跳过DC系数[0][0]）
func computeAverage(matrix [][]float64) float64 {
	sum := 0.0
	count := 0

	for i := 0; i < len(matrix); i++ {
		for j := 0; j < len(matrix[i]); j++ {
			if i == 0 && j == 0 {
				continue // 跳过DC系数
			}
			sum += matrix[i][j]
			count++
		}
	}

	return sum / float64(count)
}

// generateHash 生成哈希字符串
func generateHash(matrix [][]float64, avg float64) string {
	hash := ""
	for i := 0; i < len(matrix); i++ {
		for j := 0; j < len(matrix[i]); j++ {
			if matrix[i][j] > avg {
				hash += "1"
			} else {
				hash += "0"
			}
		}
	}
	return hash
}

// GetImageDimensions 获取图像尺寸
func GetImageDimensions(img image.Image) (width, height int) {
	bounds := img.Bounds()
	return bounds.Max.X, bounds.Max.Y
}

// CheckResolution 检查图像分辨率是否满足最低要求（800x600）
func CheckResolution(width, height int) bool {
	return width >= 800 && height >= 600
}

// ConvertToRGBA 将任意图像转换为RGBA格式
func ConvertToRGBA(img image.Image) *image.RGBA {
	bounds := img.Bounds()
	rgba := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			rgba.Set(x, y, img.At(x, y))
		}
	}
	return rgba
}

// CreateGrayscaleImage 创建灰度图像用于显示
func CreateGrayscaleImage(pixels [][]float64) *image.Gray {
	height := len(pixels)
	width := len(pixels[0])

	img := image.NewGray(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			grayValue := uint8(pixels[y][x])
			img.SetGray(x, y, color.Gray{Y: grayValue})
		}
	}

	return img
}
