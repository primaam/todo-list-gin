package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"todo-list-gin/internal/service"
)

// CategoryHandler menangani HTTP request untuk CRUD kategori to-do.
type CategoryHandler struct {
	categoryService *service.CategoryService
}

// NewCategoryHandler membuat instance CategoryHandler baru.
func NewCategoryHandler(categoryService *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{categoryService: categoryService}
}

// CreateCategoryRequest adalah struct untuk request body create kategori.
type CreateCategoryRequest struct {
	Name string `json:"name" binding:"required"`
}

// UpdateCategoryRequest adalah struct untuk request body update kategori.
type UpdateCategoryRequest struct {
	Name string `json:"name" binding:"required"`
}

// Create godoc
// @Summary Buat kategori baru
// @Description Membuat kategori to-do baru
// @Tags categories
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateCategoryRequest true "Data kategori"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /categories [post]
func (h *CategoryHandler) Create(c *gin.Context) {
	var req CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	category, err := h.categoryService.Create(userID.(uint), req.Name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":    "Kategori berhasil dibuat",
		"category":   category,
	})
}

// GetByID godoc
// @Summary Detail kategori
// @Description Mengambil detail satu kategori berdasarkan ID
// @Tags categories
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID kategori"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /categories/{id} [get]
func (h *CategoryHandler) GetByID(c *gin.Context) {
	idParam := c.Param("id")
	categoryID, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID kategori tidak valid"})
		return
	}

	userID, _ := c.Get("user_id")
	category, err := h.categoryService.GetByID(uint(categoryID), userID.(uint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Detail kategori",
		"category":  category,
	})
}

// GetAll godoc
// @Summary Semua kategori
// @Description Mengambil semua kategori milik user
// @Tags categories
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /categories [get]
func (h *CategoryHandler) GetAll(c *gin.Context) {
	userID, _ := c.Get("user_id")
	categories, err := h.categoryService.GetAll(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Daftar kategori",
		"categories":  categories,
	})
}

// Update godoc
// @Summary Update kategori
// @Description Memperbarui nama kategori
// @Tags categories
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID kategori"
// @Param request body UpdateCategoryRequest true "Data update kategori"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /categories/{id} [put]
func (h *CategoryHandler) Update(c *gin.Context) {
	idParam := c.Param("id")
	categoryID, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID kategori tidak valid"})
		return
	}

	var req UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	category, err := h.categoryService.Update(uint(categoryID), userID.(uint), req.Name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Kategori berhasil diperbarui",
		"category":  category,
	})
}

// Delete godoc
// @Summary Hapus kategori
// @Description Menghapus kategori. To-do yang menggunakan kategori ini akan menjadi Uncategorized.
// @Tags categories
// @Security BearerAuth
// @Param id path int true "ID kategori"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /categories/{id} [delete]
func (h *CategoryHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	categoryID, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID kategori tidak valid"})
		return
	}

	userID, _ := c.Get("user_id")
	if err := h.categoryService.Delete(uint(categoryID), userID.(uint)); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Kategori berhasil dihapus"})
}
