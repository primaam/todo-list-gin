package repository

import (
	"todo-list-gin/internal/model"

	"gorm.io/gorm"
)

// CategoryRepository menangani operasi database terkait kategori to-do.
type CategoryRepository struct {
	DB *gorm.DB
}

// NewCategoryRepository membuat instance CategoryRepository baru.
func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{DB: db}
}

// Create membuat kategori baru di database.
func (r *CategoryRepository) Create(category *model.Category) error {
	return r.DB.Create(category).Error
}

// GetByID mencari kategori berdasarkan ID dan user ID.
func (r *CategoryRepository) GetByID(id uint, userID uint) (*model.Category, error) {
	var category model.Category
	err := r.DB.Where("id = ? AND user_id = ?", id, userID).First(&category).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

// GetAllByUser mengambil semua kategori milik user tertentu.
func (r *CategoryRepository) GetAllByUser(userID uint) ([]model.Category, error) {
	var categories []model.Category
	err := r.DB.Where("user_id = ?", userID).Find(&categories).Error
	if err != nil {
		return nil, err
	}
	return categories, nil
}

// Update memperbarui nama kategori.
func (r *CategoryRepository) Update(category *model.Category) error {
	return r.DB.Save(category).Error
}

// Delete menghapus kategori berdasarkan ID dan user ID.
func (r *CategoryRepository) Delete(id uint, userID uint) error {
	return r.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Category{}).Error
}
