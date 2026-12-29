package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"todo-list-gin/internal/service"
)

// TodoHandler menangani HTTP request untuk CRUD to-do list.
type TodoHandler struct {
	todoService *service.TodoService
}

// NewTodoHandler membuat instance TodoHandler baru.
func NewTodoHandler(todoService *service.TodoService) *TodoHandler {
	return &TodoHandler{todoService: todoService}
}

// CreateTodoRequest adalah struct untuk request body create to-do.
type CreateTodoRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	CategoryID  *uint  `json:"category_id"`
}

// UpdateTodoRequest adalah struct untuk request body update to-do.
type UpdateTodoRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	IsCompleted bool   `json:"is_completed"`
	CategoryID  *uint  `json:"category_id"`
}

// Create godoc
// @Summary Buat to-do baru
// @Description Membuat item to-do baru, opsional dengan kategori
// @Tags todos
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateTodoRequest true "Data to-do"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /todos [post]
func (h *TodoHandler) Create(c *gin.Context) {
	var req CreateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	todo, err := h.todoService.Create(userID.(uint), req.Title, req.Description, req.CategoryID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "To-do berhasil dibuat",
		"todo":    todo,
	})
}

// GetByID godoc
// @Summary Detail to-do
// @Description Mengambil detail satu to-do berdasarkan ID
// @Tags todos
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID to-do"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /todos/{id} [get]
func (h *TodoHandler) GetByID(c *gin.Context) {
	idParam := c.Param("id")
	todoID, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID to-do tidak valid"})
		return
	}

	userID, _ := c.Get("user_id")
	todo, err := h.todoService.GetByID(uint(todoID), userID.(uint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Detail to-do",
		"todo":    todo,
	})
}

// GetAll godoc
// @Summary Semua to-do
// @Description Mengambil semua to-do milik user yang login
// @Tags todos
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /todos [get]
func (h *TodoHandler) GetAll(c *gin.Context) {
	userID, _ := c.Get("user_id")
	todos, err := h.todoService.GetAll(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Daftar to-do",
		"todos":   todos,
	})
}

// Update godoc
// @Summary Update to-do
// @Description Memperbarui data to-do (judul, deskripsi, status, kategori)
// @Tags todos
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID to-do"
// @Param request body UpdateTodoRequest true "Data update to-do"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /todos/{id} [put]
func (h *TodoHandler) Update(c *gin.Context) {
	idParam := c.Param("id")
	todoID, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID to-do tidak valid"})
		return
	}

	var req UpdateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	todo, err := h.todoService.Update(uint(todoID), userID.(uint), req.Title, req.Description, req.IsCompleted, req.CategoryID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "To-do berhasil diperbarui",
		"todo":    todo,
	})
}

// Delete godoc
// @Summary Hapus to-do
// @Description Menghapus to-do berdasarkan ID
// @Tags todos
// @Security BearerAuth
// @Param id path int true "ID to-do"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /todos/{id} [delete]
func (h *TodoHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	todoID, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID to-do tidak valid"})
		return
	}

	userID, _ := c.Get("user_id")
	if err := h.todoService.Delete(uint(todoID), userID.(uint)); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "To-do berhasil dihapus"})
}
