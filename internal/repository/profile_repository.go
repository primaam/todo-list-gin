package repository

import (
	"todo-list-gin/internal/model"

	"gorm.io/gorm"
)

// ProfileRepository menangani operasi database terkait profil pengguna.
type ProfileRepository struct {
	DB *gorm.DB
}

// NewProfileRepository membuat instance ProfileRepository baru.
func NewProfileRepository(db *gorm.DB) *ProfileRepository {
	return &ProfileRepository{DB: db}
}

// Create membuat profil baru untuk user.
func (r *ProfileRepository) Create(profile *model.Profile) error {
	return r.DB.Create(profile).Error
}

// GetByUserID mencari profil berdasarkan user ID.
func (r *ProfileRepository) GetByUserID(userID uint) (*model.Profile, error) {
	var profile model.Profile
	err := r.DB.Where("user_id = ?", userID).First(&profile).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

// Update memperbarui data profil.
func (r *ProfileRepository) Update(profile *model.Profile) error {
	return r.DB.Save(profile).Error
}
