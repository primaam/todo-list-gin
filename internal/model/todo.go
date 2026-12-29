package model

import "time"

// Todo merepresentasikan tabel todos di database.
// Item to-do list yang bisa memiliki kategori (atau Uncategorized jika tidak ada).
type Todo struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"index;not null" json:"user_id"`
	CategoryID   *uint     `gorm:"index" json:"category_id"` // pointer untuk nullable (bisa NULL)
	Title        string    `gorm:"not null" json:"title"`
	Description  string    `gorm:"type:text" json:"description"`
	IsCompleted  bool      `gorm:"default:false" json:"is_completed"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
