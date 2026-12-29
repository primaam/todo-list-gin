package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"todo-list-gin/pkg/jwt"
)

// AuthMiddleware adalah middleware Gin untuk memverifikasi JWT access token.
// Token harus disertakan di header Authorization dengan format: Bearer <token>
// Jika valid, user ID akan disimpan ke context Gin dengan key "user_id".
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Ambil header Authorization
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header diperlukan"})
			c.Abort()
			return
		}

		// Format harus: Bearer <token>
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Format Authorization header salah, gunakan Bearer <token>"})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Verifikasi token
		claims, err := jwt.VerifyToken(tokenString, jwtSecret)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid atau kadaluarsa"})
			c.Abort()
			return
		}

		// Simpan user ID ke context untuk digunakan handler selanjutnya
		c.Set("user_id", claims.UserID)
		c.Next()
	}
}
