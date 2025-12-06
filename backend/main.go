package main

import (
	"alfa-hack-backend/internal/api"
	"alfa-hack-backend/internal/database"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Загрузка переменных окружения из .env файла (если существует)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Инициализация базы данных
	// Используем переменную окружения или дефолтный путь
	dbDir := os.Getenv("DB_DIR")
	if dbDir == "" {
		dbDir = "../database"
	}
	if err := os.MkdirAll(dbDir, os.ModePerm); err != nil {
		log.Fatalf("Failed to create database directory: %v", err)
	}
	dbPath := filepath.Join(dbDir, "alfa_hack.db")
	db, err := database.InitDB(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Создание таблиц
	if err := database.CreateTables(db); err != nil {
		log.Fatalf("Failed to create tables: %v", err)
	}

	// Инициализация роутера
	router := gin.Default()

	// Настройка CORS
	config := cors.DefaultConfig()
	// Разрешаем запросы с указанных origins (можно указать несколько через запятую)
	allowedOrigins := os.Getenv("CORS_ORIGINS")
	if allowedOrigins == "" {
		allowedOrigins = "http://localhost:3000"
	}
	// Поддержка нескольких origins через запятую
	originsList := []string{}
	for _, origin := range strings.Split(allowedOrigins, ",") {
		origin = strings.TrimSpace(origin)
		if origin != "" {
			originsList = append(originsList, origin)
		}
	}
	if len(originsList) == 0 {
		originsList = []string{"http://localhost:3000"}
	}
	config.AllowOrigins = originsList
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	config.AllowCredentials = true
	router.Use(cors.New(config))

	// Статический сервер для загруженных файлов (аватары и файлы)
	uploadsDir := os.Getenv("UPLOADS_DIR")
	if uploadsDir == "" {
		uploadsDir = "./uploads"
	}
	router.Static("/uploads", uploadsDir)

	// Инициализация API handlers
	apiHandler := api.NewHandler(db)

	// API routes
	apiRoutes := router.Group("/api")
	{
		// Аутентификация
		apiRoutes.POST("/register", apiHandler.Register)
		apiRoutes.POST("/login", apiHandler.Login)

		// Защищенные routes
		protected := apiRoutes.Group("/")
		protected.Use(apiHandler.AuthMiddleware())
		{
			// Пользователь
			protected.GET("/user", apiHandler.GetUser)
			protected.PUT("/user/profile", apiHandler.UpdateProfile)
			protected.PUT("/user/password", apiHandler.ChangePassword)
			protected.POST("/user/avatar", apiHandler.UploadAvatar)

			// Файлы
			protected.POST("/files/upload", apiHandler.UploadFile)
			protected.GET("/files", apiHandler.GetFiles)
			protected.DELETE("/files/:id", apiHandler.DeleteFile)

			// Чаты
			protected.POST("/chats", apiHandler.CreateChat)
			protected.GET("/chats", apiHandler.GetChats)
			protected.DELETE("/chats/:id", apiHandler.DeleteChat)

			// Сообщения
			protected.POST("/chat", apiHandler.SendMessage)
			protected.GET("/chat/:chatId/history", apiHandler.GetChatHistory)
			protected.GET("/chat/:chatId/export", apiHandler.ExportChatHistory)
			protected.PUT("/messages/:id", apiHandler.UpdateMessage)

			// Информация
			protected.GET("/censor/words", apiHandler.GetCensorWords)
		}
	}

	// Запуск сервера
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
