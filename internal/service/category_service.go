package service

import (
	"errors"

	"todo-list-gin/internal/model"
	"todo-list-gin/internal/repository"
)

// CategoryService menangani bisnis logika CRUD kategori to-do.
type CategoryService struct {
	categoryRepo *repository.CategoryRepository
}

// NewCategoryService membuat instance CategoryService baru.
func NewCategoryService(categoryRepo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{
		categoryRepo: categoryRepo,
	}
}

// Create membuat kategori baru untuk user.
func (s *CategoryService) Create(userID uint, name string) (*model.Category, error) {
	category := &model.Category{
		UserID: userID,
		Name:   name,
	}

	if err := s.categoryRepo.Create(category); err != nil {
		return nil, err
	}

	return category, nil
}

// GetByID mengambil detail satu kategori berdasarkan ID.
func (s *CategoryService) GetByID(id uint, userID uint) (*model.Category, error) {
	return s.categoryRepo.GetByID(id, userID)
}

// GetAll mengambil semua kategori milik user.
func (s *CategoryService) GetAll(userID uint) ([]model.Category, error) {
	return s.categoryRepo.GetAllByUser(userID)
}

// Update memperbarui nama kategori.
func (s *CategoryService) Update(id uint, userID uint, name string) (*model.Category, error) {
	category, err := s.categoryRepo.GetByID(id, userID)
	if err != nil {
		return nil, errors.New("kategori tidak ditemukan")
	}

	category.Name = name
	if err := s.categoryRepo.Update(category); err != nil {
		return nil, err
	}

	return category, nil
}

// Delete menghapus kategori berdasarkan ID.
// To-do yang menggunakan kategori ini akan menjadi NULL (Uncategorized).
func (s *CategoryService) Delete(id uint, userID uint) error {
	_, err := s.categoryRepo.GetByID(id, userID)
	if err != nil {
		return errors.New("kategori tidak ditemukan")
	}

	return s.categoryRepo.Delete(id, userID)
}
