package service

import (
	"errors"

	"todo-list-gin/internal/model"
	"todo-list-gin/internal/repository"
)

// ProfileService menangani bisnis logika CRUD profil pengguna.
type ProfileService struct {
	profileRepo *repository.ProfileRepository
}

// NewProfileService membuat instance ProfileService baru.
func NewProfileService(profileRepo *repository.ProfileRepository) *ProfileService {
	return &ProfileService{
		profileRepo: profileRepo,
	}
}

// Create membuat profil baru untuk user.
func (s *ProfileService) Create(userID uint, nickname, address string, birthDate *string, profilePhotoURL string) (*model.Profile, error) {
	// Cek apakah profil sudah ada
	existing, _ := s.profileRepo.GetByUserID(userID)
	if existing != nil {
		return nil, errors.New("profil sudah ada untuk user ini")
	}

	var parsedBirthDate *string
	if birthDate != nil {
		parsedBirthDate = birthDate
	}

	profile := &model.Profile{
		UserID:          userID,
		Nickname:        nickname,
		Address:         address,
		ProfilePhotoURL: profilePhotoURL,
	}

	// Catat: BirthDate disimpan sebagai *time.Time di model,
	// tapi di sini sederhanakan dengan string untuk input awal.
	_ = parsedBirthDate

	if err := s.profileRepo.Create(profile); err != nil {
		return nil, err
	}

	return profile, nil
}

// GetByUserID mengambil profil berdasarkan user ID.
func (s *ProfileService) GetByUserID(userID uint) (*model.Profile, error) {
	return s.profileRepo.GetByUserID(userID)
}

// Update memperbarui data profil (nickname, address, photo URL, dll).
func (s *ProfileService) Update(userID uint, nickname, address, profilePhotoURL string) (*model.Profile, error) {
	profile, err := s.profileRepo.GetByUserID(userID)
	if err != nil {
		return nil, errors.New("profil tidak ditemukan")
	}

	profile.Nickname = nickname
	profile.Address = address
	profile.ProfilePhotoURL = profilePhotoURL

	if err := s.profileRepo.Update(profile); err != nil {
		return nil, err
	}

	return profile, nil
}
