package repository

import (
	"todo-list-gin/internal/model"

	"gorm.io/gorm"
)

// TodoRepository menangani operasi database terkait to-do list.
type TodoRepository struct {
	DB *gorm.DB
}

// NewTodoRepository membuat instance TodoRepository baru.
func NewTodoRepository(db *gorm.DB) *TodoRepository {
	return &TodoRepository{DB: db}
}

// Create membuat to-do baru di database.
func (r *TodoRepository) Create(todo *model.Todo) error {
	return r.DB.Create(todo).Error
}

// GetByID mencari to-do berdasarkan ID dan user ID.
// Memastikan user hanya bisa mengakses to-do miliknya sendiri.
func (r *TodoRepository) GetByID(id uint, userID uint) (*model.Todo, error) {
	var todo model.Todo
	err := r.DB.Where("id = ? AND user_id = ?", id, userID).First(&todo).Error
	if err != nil {
		return nil, err
	}
	return &todo, nil
}

// GetAllByUser mengambil semua to-do milik user tertentu.
// Memuat data kategori (Preload) agar nama kategori ikut muncul.
func (r *TodoRepository) GetAllByUser(userID uint) ([]model.Todo, error) {
	var todos []model.Todo
	err := r.DB.Preload("Category").Where("user_id = ?", userID).Find(&todos).Error
	if err != nil {
		return nil, err
	}
	return todos, nil
}

// Update memperbarui data to-do berdasarkan ID.
func (r *TodoRepository) Update(todo *model.Todo) error {
	return r.DB.Save(todo).Error
}

// Delete menghapus to-do berdasarkan ID dan user ID.
func (r *TodoRepository) Delete(id uint, userID uint) error {
	return r.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Todo{}).Error
}
