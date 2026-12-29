package config

import (
	"os"
	"strconv"
	"time"
)

// Config menyimpan semua konfigurasi aplikasi yang dibaca dari environment variable.
// Struct ini digunakan di seluruh aplikasi untuk mengakses nilai konfigurasi.
type Config struct {
	AppPort           string
	DBHost            string
	DBPort            string
	DBUser            string
	DBPassword        string
	DBName            string
	DBSSLMode         string
	JWTSecret         string
	JWTAccessExpiry   time.Duration
	JWTRefreshExpiry  time.Duration
	JWTRefreshRememberMeExpiry time.Duration
}

// Load membaca konfigurasi dari environment variable dan mengembalikan struct Config.
// Jika environment variable tidak ditemukan, akan digunakan nilai default.
func Load() *Config {
	return &Config{
		AppPort:  getEnv("APP_PORT", "8080"),
		DBHost:   getEnv("DB_HOST", "localhost"),
		DBPort:   getEnv("DB_PORT", "5432"),
		DBUser:   getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:   getEnv("DB_NAME", "todo_list"),
		DBSSLMode: getEnv("DB_SSLMODE", "disable"),
		JWTSecret:        getEnv("JWT_SECRET", "default_secret_change_me"),
		JWTAccessExpiry:  time.Duration(getEnvInt("JWT_ACCESS_TOKEN_EXPIRY_MINUTES", 15)) * time.Minute,
		JWTRefreshExpiry: time.Duration(getEnvInt("JWT_REFRESH_TOKEN_EXPIRY_HOURS", 24)) * time.Hour,
		JWTRefreshRememberMeExpiry: time.Duration(getEnvInt("JWT_REFRESH_TOKEN_REMEMBER_ME_HOURS", 168)) * time.Hour,
	}
}

// getEnv membaca environment variable dengan key tertentu.
// Jika tidak ditemukan, mengembalikan fallback (nilai default).
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

// getEnvInt membaca environment variable sebagai integer.
// Jika tidak ditemukan atau tidak valid, mengembalikan fallback.
func getEnvInt(key string, fallback int) int {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return fallback
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return fallback
	}
	return value
}
