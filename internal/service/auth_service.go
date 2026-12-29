package service

import (
	"errors"
	"time"

	"todo-list-gin/internal/model"
	"todo-list-gin/internal/repository"
	"todo-list-gin/pkg/jwt"
	pkgpassword "todo-list-gin/pkg/password"
)

// AuthService menangani bisnis logika autentikasi: signup, login, logout, change password.
type AuthService struct {
	authRepo     *repository.AuthRepository
	jwtSecret    string
	accessExpiry  time.Duration
	refreshExpiry time.Duration
	refreshRememberMeExpiry time.Duration
}

// NewAuthService membuat instance AuthService baru.
func NewAuthService(authRepo *repository.AuthRepository, jwtSecret string, accessExpiry, refreshExpiry, refreshRememberMeExpiry time.Duration) *AuthService {
	return &AuthService{
		authRepo:                    authRepo,
		jwtSecret:                   jwtSecret,
		accessExpiry:                accessExpiry,
		refreshExpiry:               refreshExpiry,
		refreshRememberMeExpiry:     refreshRememberMeExpiry,
	}
}

// Signup mendaftarkan user baru.
// Meng-hash password sebelum disimpan ke database.
func (s *AuthService) Signup(email, password, fullName string) (*model.User, error) {
	// Cek apakah email sudah terdaftar
	existingUser, _ := s.authRepo.GetUserByEmail(email)
	if existingUser != nil {
		return nil, errors.New("email sudah terdaftar")
	}

	// Hash password untuk keamanan
	hashedPassword, err := pkgpassword.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Email:    email,
		Password: hashedPassword,
		FullName: fullName,
	}

	if err := s.authRepo.CreateUser(user); err != nil {
		return nil, err
	}

	return user, nil
}

// Login memverifikasi email dan password, lalu menghasilkan access token dan refresh token.
// rememberMe menentukan masa berlaku refresh token (7 hari jika true, 24 jam jika false).
func (s *AuthService) Login(email, password string, rememberMe bool) (string, string, error) {
	user, err := s.authRepo.GetUserByEmail(email)
	if err != nil {
		return "", "", errors.New("email atau password salah")
	}

	// Verifikasi password dengan bcrypt
	if !pkgpassword.CheckPassword(password, user.Password) {
		return "", "", errors.New("email atau password salah")
	}

	// Tentukan masa berlaku refresh token
	refreshExpiry := s.refreshExpiry
	if rememberMe {
		refreshExpiry = s.refreshRememberMeExpiry
	}

	// Buat access token (15 menit)
	accessToken, err := jwt.NewAccessToken(user.ID, s.jwtSecret, s.accessExpiry)
	if err != nil {
		return "", "", err
	}

	// Buat refresh token (24 jam atau 7 hari)
	refreshToken, err := jwt.NewRefreshToken(user.ID, s.jwtSecret, refreshExpiry)
	if err != nil {
		return "", "", err
	}

	// Simpan refresh token ke database
	expiresAt := time.Now().Add(refreshExpiry)
	rtModel := &model.RefreshToken{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: expiresAt,
	}
	if err := s.authRepo.CreateRefreshToken(rtModel); err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// RefreshAccessToken menggunakan refresh token lama untuk membuat access token baru.
// Digunakan ketika access token sudah kadaluarsa tapi refresh token masih valid.
func (s *AuthService) RefreshAccessToken(refreshTokenString string) (string, string, error) {
	// Verifikasi refresh token
	claims, err := jwt.VerifyToken(refreshTokenString, s.jwtSecret)
	if err != nil {
		return "", "", errors.New("refresh token tidak valid")
	}

	// Cek apakah refresh token masih ada di database dan belum expired
	storedToken, err := s.authRepo.GetRefreshToken(refreshTokenString)
	if err != nil {
		return "", "", errors.New("refresh token tidak ditemukan")
	}

	if time.Now().After(storedToken.ExpiresAt) {
		return "", "", errors.New("refresh token sudah kadaluarsa")
	}

	// Buat access token baru
	accessToken, err := jwt.NewAccessToken(claims.UserID, s.jwtSecret, s.accessExpiry)
	if err != nil {
		return "", "", err
	}

	// Buat refresh token baru (rotate token untuk keamanan)
	newRefreshToken, err := jwt.NewRefreshToken(claims.UserID, s.jwtSecret, s.refreshExpiry)
	if err != nil {
		return "", "", err
	}

	// Hapus refresh token lama dan simpan yang baru
	_ = s.authRepo.DeleteRefreshToken(refreshTokenString)
	expiresAt := time.Now().Add(s.refreshExpiry)
	_ = s.authRepo.CreateRefreshToken(&model.RefreshToken{
		UserID:    claims.UserID,
		Token:     newRefreshToken,
		ExpiresAt: expiresAt,
	})

	return accessToken, newRefreshToken, nil
}

// ChangePassword mengganti password user setelah memverifikasi password lama.
// Semua refresh token akan dihapus agar session lama terpaksa login ulang.
func (s *AuthService) ChangePassword(userID uint, oldPassword, newPassword string) error {
	user, err := s.authRepo.GetUserByID(userID)
	if err != nil {
		return errors.New("user tidak ditemukan")
	}

	// Verifikasi password lama
	if !pkgpassword.CheckPassword(oldPassword, user.Password) {
		return errors.New("password lama salah")
	}

	// Hash password baru
	hashedPassword, err := pkgpassword.HashPassword(newPassword)
	if err != nil {
		return err
	}

	user.Password = hashedPassword
	if err := s.authRepo.DB.Save(user).Error; err != nil {
		return err
	}

	// Cabut semua refresh token agar semua perangkat harus login ulang
	return s.authRepo.DeleteAllUserRefreshTokens(userID)
}
