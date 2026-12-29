package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims adalah custom claims untuk JWT access token.
// Berisi informasi user yang disematkan ke dalam token.
type Claims struct {
	UserID uint `json:"user_id"`
	jwt.RegisteredClaims
}

// NewAccessToken membuat access token baru yang berlaku dalam waktu tertentu.
// accessTokenExpiry menentukan masa berlaku token (misalnya 15 menit).
func NewAccessToken(userID uint, secret string, expiry time.Duration) (string, error) {
	expirationTime := time.Now().Add(expiry)

	claims := &Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			Subject:   "",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// NewRefreshToken membuat refresh token baru yang berlaku dalam waktu tertentu.
// refreshTokenExpiry menentukan masa berlaku token (misalnya 24 jam atau 7 hari).
func NewRefreshToken(userID uint, secret string, expiry time.Duration) (string, error) {
	expirationTime := time.Now().Add(expiry)

	claims := &Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// VerifyToken memverifikasi validitas JWT token dan mengembalikan claims jika valid.
// Digunakan untuk memastikan token tidak kadaluarsa dan tanda tangan cocok.
func VerifyToken(tokenString, secret string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, err
	}

	return claims, nil
}
