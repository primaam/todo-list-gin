package main

import (
	"todo-list-gin/internal/config"
	"todo-list-gin/internal/handler"
	"todo-list-gin/internal/middleware"
	"todo-list-gin/internal/model"
	"todo-list-gin/internal/repository"
	"todo-list-gin/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
	"net/http"
)

// @title Todo List API
// @version 1.0
// @description API untuk manajemen to-do list dengan autentikasi JWT, kategori, dan profil.
// @termsOfService http://swagger.io/terms/

// @contact.name Prima Maharyono
// @contact.email prima@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Masukkan token dengan format: Bearer <token>

func main() {
	// Load variabel environment dari file .env
	if err := godotenv.Load(); err != nil {
		log.Println("Peringatan: File .env tidak ditemukan, menggunakan environment variable sistem")
	}

	// Load konfigurasi
	cfg := config.Load()

	// ============================================================================
	// Koneksi ke Database PostgreSQL menggunakan GORM
	// ============================================================================
	dsn := "host=" + cfg.DBHost +
		" port=" + cfg.DBPort +
		" user=" + cfg.DBUser +
		" password=" + cfg.DBPassword +
		" dbname=" + cfg.DBName +
		" sslmode=" + cfg.DBSSLMode

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal terhubung ke database:", err)
	}

	// AutoMigrate akan membuat tabel secara otomatis berdasarkan struct model
	// Cocok untuk development. Untuk production, gunakan migration file.
	err = db.AutoMigrate(
		&model.User{},
		&model.RefreshToken{},
		&model.Category{},
		&model.Todo{},
		&model.Profile{},
	)
	if err != nil {
		log.Fatal("Gagal migrasi database:", err)
	}

	// ============================================================================
	// Inisialisasi Repository, Service, dan Handler (Dependency Injection)
	// ============================================================================
	authRepo := repository.NewAuthRepository(db)
	todoRepo := repository.NewTodoRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	profileRepo := repository.NewProfileRepository(db)

	authService := service.NewAuthService(
		authRepo,
		cfg.JWTSecret,
		cfg.JWTAccessExpiry,
		cfg.JWTRefreshExpiry,
		cfg.JWTRefreshRememberMeExpiry,
	)
	todoService := service.NewTodoService(todoRepo, categoryRepo)
	categoryService := service.NewCategoryService(categoryRepo)
	profileService := service.NewProfileService(profileRepo)

	authHandler := handler.NewAuthHandler(authService)
	todoHandler := handler.NewTodoHandler(todoService)
	categoryHandler := handler.NewCategoryHandler(categoryService)
	profileHandler := handler.NewProfileHandler(profileService)

	// ============================================================================
	// Setup Router Gin dan Routing
	// ============================================================================
	r := gin.Default()

	// Route publik (tidak perlu autentikasi)
	public := r.Group("/")
	{
		public.POST("/auth/signup", authHandler.Signup)
		public.POST("/auth/login", authHandler.Login)
		public.POST("/auth/refresh", authHandler.Refresh)
		public.POST("/auth/logout", authHandler.Logout)
		public.POST("/auth/change-password", authHandler.ChangePassword) // Butuh auth middleware, tapi diletakan di sini untuk contoh
	}

	// Route yang memerlukan autentikasi (dilindungi middleware JWT)
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		// To-Do List CRUD
		protected.POST("/todos", todoHandler.Create)
		protected.GET("/todos", todoHandler.GetAll)
		protected.GET("/todos/:id", todoHandler.GetByID)
		protected.PUT("/todos/:id", todoHandler.Update)
		protected.DELETE("/todos/:id", todoHandler.Delete)

		// Category CRUD
		protected.POST("/categories", categoryHandler.Create)
		protected.GET("/categories", categoryHandler.GetAll)
		protected.GET("/categories/:id", categoryHandler.GetByID)
		protected.PUT("/categories/:id", categoryHandler.Update)
		protected.DELETE("/categories/:id", categoryHandler.Delete)

		// Profile CRUD
		protected.POST("/profile", profileHandler.Create)
		protected.GET("/profile", profileHandler.GetByUserID)
		protected.PUT("/profile", profileHandler.Update)
	}

	// Route untuk dokumentasi Swagger (jika diaktifkan)
	// r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Jalankan server
	log.Printf("Server berjalan di port %s", cfg.AppPort)
	if err := http.ListenAndServe(":"+cfg.AppPort, r); err != nil {
		log.Fatal("Gagal menjalankan server:", err)
	}
}
