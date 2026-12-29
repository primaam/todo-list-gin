package password

import (
	"golang.org/x/crypto/bcrypt"
)

// HashPassword mengubah password plainteks menjadi hash bcrypt.
// Hash ini aman untuk disimpan di database karena tidak bisa dibalik (one-way).
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword membandingkan password plainteks dengan hash bcrypt yang tersimpan.
// Mengembalikan true jika password cocok, false jika tidak cocok.
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
