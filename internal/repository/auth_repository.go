package repository

import (
	"todo-list-gin/internal/model"

	"gorm.io/gorm"
)

// AuthRepository menangani operasi database terkait autentikasi (user dan refresh token).
// Digunakan oleh AuthService untuk menyimpan dan mencari data user.
type AuthRepository struct {
	DB *gorm.DB
}

// NewAuthRepository membuat instance AuthRepository baru.
func NewAuthRepository(db *gorm.DB) *AuthRepository {
	return &AuthRepository{DB: db}
}

// CreateUser menyimpan user baru ke database.
func (r *AuthRepository) CreateUser(user *model.User) error {
	return r.DB.Create(user).Error
}

// GetUserByEmail mencari user berdasarkan email.
// Digunakan saat login untuk memverifikasi apakah email terdaftar.
func (r *AuthRepository) GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	err := r.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByID mencari user berdasarkan ID.
func (r *AuthRepository) GetUserByID(id uint) (*model.User, error) {
	var user model.User
	err := r.DB.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// CreateRefreshToken menyimpan refresh token baru ke database.
func (r *AuthRepository) CreateRefreshToken(token *model.RefreshToken) error {
	return r.DB.Create(token).Error
}

// GetRefreshToken mencari refresh token berdasarkan string token.
func (r *AuthRepository) GetRefreshToken(tokenString string) (*model.RefreshToken, error) {
	var token model.RefreshToken
	err := r.DB.Where("token = ?", tokenString).First(&token).Error
	if err != nil {
		return nil, err
	}
	return &token, nil
}

// DeleteRefreshToken menghapus refresh token dari database.
// Digunakan saat logout atau ganti password.
func (r *AuthRepository) DeleteRefreshToken(tokenString string) error {
	return r.DB.Where("token = ?", tokenString).Delete(&model.RefreshToken{}).Error
}

// DeleteAllUserRefreshTokens menghapus semua refresh token milik user.
// Digunakan saat ganti password untuk mencabut semua session aktif.
func (r *AuthRepository) DeleteAllUserRefreshTokens(userID uint) error {
	return r.DB.Where("user_id = ?", userID).Delete(&model.RefreshToken{}).Error
}
