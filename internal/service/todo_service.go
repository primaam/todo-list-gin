package service

import (
	"errors"

	"todo-list-gin/internal/model"
	"todo-list-gin/internal/repository"
)

// TodoService menangani bisnis logika CRUD to-do list.
type TodoService struct {
	todoRepo     *repository.TodoRepository
	categoryRepo *repository.CategoryRepository
}

// NewTodoService membuat instance TodoService baru.
func NewTodoService(todoRepo *repository.TodoRepository, categoryRepo *repository.CategoryRepository) *TodoService {
	return &TodoService{
		todoRepo:     todoRepo,
		categoryRepo: categoryRepo,
	}
}

// Create membuat to-do baru. Jika CategoryID diberikan, verifikasi bahwa kategori milik user tersebut.
func (s *TodoService) Create(userID uint, title, description string, categoryID *uint) (*model.Todo, error) {
	// Jika ada category ID, verifikasi miliknya
	if categoryID != nil {
		_, err := s.categoryRepo.GetByID(*categoryID, userID)
		if err != nil {
			return nil, errors.New("kategori tidak ditemukan atau bukan milik Anda")
		}
	}

	todo := &model.Todo{
		UserID:       userID,
		CategoryID:   categoryID,
		Title:        title,
		Description:  description,
		IsCompleted:  false,
	}

	if err := s.todoRepo.Create(todo); err != nil {
		return nil, err
	}

	return todo, nil
}

// GetByID mengambil detail satu to-do berdasarkan ID.
func (s *TodoService) GetByID(id uint, userID uint) (*model.Todo, error) {
	return s.todoRepo.GetByID(id, userID)
}

// GetAll mengambil semua to-do milik user.
func (s *TodoService) GetAll(userID uint) ([]model.Todo, error) {
	return s.todoRepo.GetAllByUser(userID)
}

// Update memperbarui data to-do (judul, deskripsi, status, kategori).
func (s *TodoService) Update(id uint, userID uint, title, description string, isCompleted bool, categoryID *uint) (*model.Todo, error) {
	todo, err := s.todoRepo.GetByID(id, userID)
	if err != nil {
		return nil, errors.New("to-do tidak ditemukan")
	}

	// Verifikasi kategori jika diubah
	if categoryID != nil {
		_, err := s.categoryRepo.GetByID(*categoryID, userID)
		if err != nil {
			return nil, errors.New("kategori tidak ditemukan atau bukan milik Anda")
		}
	}

	todo.Title = title
	todo.Description = description
	todo.IsCompleted = isCompleted
	todo.CategoryID = categoryID

	if err := s.todoRepo.Update(todo); err != nil {
		return nil, err
	}

	return todo, nil
}

// Delete menghapus to-do berdasarkan ID.
func (s *TodoService) Delete(id uint, userID uint) error {
	_, err := s.todoRepo.GetByID(id, userID)
	if err != nil {
		return errors.New("to-do tidak ditemukan")
	}

	return s.todoRepo.Delete(id, userID)
}
