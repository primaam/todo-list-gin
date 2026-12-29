package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"todo-list-gin/internal/service"
)

// ProfileHandler menangani HTTP request untuk CRUD profil pengguna.
type ProfileHandler struct {
	profileService *service.ProfileService
}

// NewProfileHandler membuat instance ProfileHandler baru.
func NewProfileHandler(profileService *service.ProfileService) *ProfileHandler {
	return &ProfileHandler{profileService: profileService}
}

// CreateProfileRequest adalah struct untuk request body create profil.
type CreateProfileRequest struct {
	Nickname        string `json:"nickname"`
	Address         string `json:"address"`
	ProfilePhotoURL string `json:"profile_photo_url"`
}

// UpdateProfileRequest adalah struct untuk request body update profil.
type UpdateProfileRequest struct {
	Nickname        string `json:"nickname"`
	Address         string `json:"address"`
	ProfilePhotoURL string `json:"profile_photo_url"`
}

// Create godoc
// @Summary Buat profil baru
// @Description Membuat profil pengguna (nickname, alamat, foto profil)
// @Tags profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateProfileRequest true "Data profil"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /profile [post]
func (h *ProfileHandler) Create(c *gin.Context) {
	var req CreateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	profile, err := h.profileService.Create(userID.(uint), req.Nickname, req.Address, nil, req.ProfilePhotoURL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "Profil berhasil dibuat",
		"profile":  profile,
	})
}

// GetByUserID godoc
// @Summary Detail profil
// @Description Mengambil profil berdasarkan user yang login
// @Tags profile
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /profile [get]
func (h *ProfileHandler) GetByUserID(c *gin.Context) {
	userID, _ := c.Get("user_id")
	profile, err := h.profileService.GetByUserID(userID.(uint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Detail profil",
		"profile":  profile,
	})
}

// Update godoc
// @Summary Update profil
// @Description Memperbarui data profil pengguna
// @Tags profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body UpdateProfileRequest true "Data update profil"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /profile [put]
func (h *ProfileHandler) Update(c *gin.Context) {
	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	profile, err := h.profileService.Update(userID.(uint), req.Nickname, req.Address, req.ProfilePhotoURL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Profil berhasil diperbarui",
		"profile":  profile,
	})
}
