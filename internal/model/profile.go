package model

import "time"

// Profile merepresentasikan tabel profiles di database.
// Berisi detail profil pengguna, dengan pemisahan data publik dan sensitif.
//
// Data yang TAMPIL di UI (publik): Nickname, ProfilePhotoURL
// Data yang TIDAK tampil di UI (sensitif/private): FullName (di users), BirthDate, Address
type Profile struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	UserID          uint      `gorm:"uniqueIndex;not null" json:"user_id"`
	Nickname        string    `json:"nickname"`           // Tampil di UI
	BirthDate       *time.Time `json:"birth_date,omitempty"` // Sensitif, tidak tampil di UI publik
	Address         string    `json:"address,omitempty"`  // Sensitif, tidak tampil di UI publik
	ProfilePhotoURL string    `json:"profile_photo_url"`   // Tampil di UI
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
