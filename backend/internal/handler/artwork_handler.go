package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"software/backend/internal/model"
	"software/backend/internal/service"
)

// ArtworkHandler HTTP处理器
type ArtworkHandler struct {
	service *service.ArtworkService
}

// NewArtworkHandler 创建处理器
func NewArtworkHandler(service *service.ArtworkService) *ArtworkHandler {
	return &ArtworkHandler{
		service: service,
	}
}

// HandleUpload 处理图片上传
func (h *ArtworkHandler) HandleUpload(w http.ResponseWriter, r *http.Request) {
	// 设置CORS头
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}

	// 解析请求
	var req model.UploadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, "请求数据格式错误", http.StatusBadRequest)
		return
	}

	// 处理上传
	response, err := h.service.ProcessUpload(req.ImageData)
	if err != nil {
		respondWithJSON(w, response, http.StatusOK)
		return
	}

	respondWithJSON(w, response, http.StatusOK)
}

// HandleRegister 处理版权登记
func (h *ArtworkHandler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	// 设置CORS头
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}

	// 解析请求
	var req model.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, "请求数据格式错误", http.StatusBadRequest)
		return
	}

	// 验证必填字段
	if req.Title == "" || req.Author == "" || req.CreatedAt == "" ||
		req.ArtworkType == "" || req.Phone == "" || req.ImagePath == "" {
		respondWithError(w, "请填写所有必填字段", http.StatusBadRequest)
		return
	}

	// 处理登记
	response, err := h.service.RegisterArtwork(&req)
	if err != nil {
		respondWithJSON(w, response, http.StatusOK)
		return
	}

	respondWithJSON(w, response, http.StatusOK)
}

// HandleGetArtworks 获取所有作品
func (h *ArtworkHandler) HandleGetArtworks(w http.ResponseWriter, r *http.Request) {
	// 设置CORS头
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "GET" {
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}

	artworks, err := h.service.GetAllArtworks()
	if err != nil {
		respondWithError(w, "获取作品列表失败", http.StatusInternalServerError)
		return
	}

	respondWithJSON(w, artworks, http.StatusOK)
}

// HandleGetArtwork 获取单个作品
func (h *ArtworkHandler) HandleGetArtwork(w http.ResponseWriter, r *http.Request) {
	// 设置CORS头
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "GET" {
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}

	// 获取ID参数
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, "无效的作品ID", http.StatusBadRequest)
		return
	}

	artwork, err := h.service.GetArtworkByID(id)
	if err != nil {
		respondWithError(w, "作品不存在", http.StatusNotFound)
		return
	}

	respondWithJSON(w, artwork, http.StatusOK)
}

// respondWithJSON 返回JSON响应
func respondWithJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// respondWithError 返回错误响应
func respondWithError(w http.ResponseWriter, message string, statusCode int) {
	response := map[string]interface{}{
		"success": false,
		"message": message,
	}
	respondWithJSON(w, response, statusCode)
}
