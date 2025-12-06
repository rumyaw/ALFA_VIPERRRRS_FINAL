package api

import (
	"alfa-hack-backend/internal/ai"
	"alfa-hack-backend/internal/models"
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	db *sql.DB
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{db: db}
}

// Register - регистрация нового пользователя
func (h *Handler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Проверка существования пользователя по login (уникальный)
	var existingID string
	err := h.db.QueryRow("SELECT id FROM users WHERE login = ?", req.Login).Scan(&existingID)
	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Login already exists"})
		return
	} else if err != sql.ErrNoRows {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Хеширование пароля
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	// Создание пользователя
	userID := uuid.New().String()
	_, err = h.db.Exec(
		"INSERT INTO users (id, login, username, password_hash, business_name, specialization, avatar_path) VALUES (?, ?, ?, ?, ?, ?, ?)",
		userID, req.Login, req.Username, string(hashedPassword), req.BusinessName, req.Specialization, "",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	// Генерация JWT токена
	token := generateToken(userID, req.Username)
	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user": gin.H{
			"id":             userID,
			"login":          req.Login,
			"username":       req.Username,
			"business_name": req.BusinessName,
			"specialization": req.Specialization,
		},
	})
}

// Login - вход пользователя
func (h *Handler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	err := h.db.QueryRow(
		"SELECT id, login, username, password_hash, business_name, specialization, avatar_path FROM users WHERE login = ?",
		req.Login,
	).Scan(&user.ID, &user.Login, &user.Username, &user.PasswordHash, &user.BusinessName, &user.Specialization, &user.AvatarPath)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Проверка пароля
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Генерация JWT токена
	token := generateToken(user.ID, user.Username)
	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user": gin.H{
			"id":             user.ID,
			"login":          user.Login,
			"username":       user.Username,
			"specialization": user.Specialization,
		},
	})
}

// UploadFile - загрузка файла
func (h *Handler) UploadFile(c *gin.Context) {
	userID := c.GetString("user_id")

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File is required"})
		return
	}
	defer file.Close()

	// Создание директории для файлов пользователя
	uploadsBaseDir := os.Getenv("UPLOADS_DIR")
	if uploadsBaseDir == "" {
		uploadsBaseDir = "../uploads"
	}
	uploadDir := filepath.Join(uploadsBaseDir, userID)
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create upload directory"})
		return
	}

	// Сохранение файла
	fileID := uuid.New().String()
	fileExt := filepath.Ext(header.Filename)
	filePath := filepath.Join(uploadDir, fileID+fileExt)

	dst, err := os.Create(filePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	// Сохранение информации о файле в БД
	fileSize := header.Size
	fileType := strings.ToLower(fileExt[1:]) // убираем точку

	// Если это изображение, описываем его через llama3.2-vision:11b
	// llama3.2-vision:11b работает ТОЛЬКО здесь, при загрузке изображения
	// Она НЕ пишет в чат, только создает описание, которое сохраняется в БД
	var imageDescription string
	if fileType == "jpg" || fileType == "jpeg" || fileType == "png" || fileType == "gif" || fileType == "bmp" {
		fmt.Printf("DEBUG: [ЗАГРУЗКА] Обнаружено изображение %s (путь: %s), запускаю описание через вторую модель\n", header.Filename, filePath)
		fmt.Printf("DEBUG: [ЗАГРУЗКА] Вторая модель опишет изображение и сохранит описание в БД\n")
		fmt.Printf("DEBUG: [ЗАГРУЗКА] Описание будет передано основной модели (akdengi/saiga-llama3-8b:latest) как текст\n")
		
		// Проверяем, что файл существует перед описанием
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			fmt.Printf("ERROR: [ЗАГРУЗКА] Файл изображения не найден по пути: %s\n", filePath)
			imageDescription = ""
		} else {
			description, err := ai.DescribeImage(filePath)
			if err != nil {
				fmt.Printf("ERROR: [ЗАГРУЗКА] Не удалось описать изображение %s: %v\n", header.Filename, err)
				fmt.Printf("ERROR: [ЗАГРУЗКА] Детали ошибки: тип ошибки - %T, сообщение - %s\n", err, err.Error())
				imageDescription = "" // Продолжаем без описания, но файл сохраним
			} else if description == "" {
				fmt.Printf("WARNING: [ЗАГРУЗКА] Описание изображения %s получено, но оно пустое\n", header.Filename)
				imageDescription = ""
			} else {
				imageDescription = description
				fmt.Printf("DEBUG: [ЗАГРУЗКА] Изображение %s успешно описано, длина описания: %d символов\n", header.Filename, len(description))
				fmt.Printf("DEBUG: [ЗАГРУЗКА] Описание сохранено в БД и будет использовано основной моделью при ответах в чат\n")
			}
		}
	}

	_, err = h.db.Exec(
		"INSERT INTO files (id, user_id, filename, file_path, file_type, file_size, image_description) VALUES (?, ?, ?, ?, ?, ?, ?)",
		fileID, userID, header.Filename, filePath, fileType, fileSize, imageDescription,
	)
	if err != nil {
		os.Remove(filePath)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file info"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":         fileID,
		"filename":   header.Filename,
		"file_type":  fileType,
		"file_size":  fileSize,
		"uploaded_at": time.Now(),
	})
}

// GetFiles - получение списка файлов пользователя (только не удаленные)
func (h *Handler) GetFiles(c *gin.Context) {
	userID := c.GetString("user_id")

	rows, err := h.db.Query(
		"SELECT id, filename, file_type, file_size, uploaded_at FROM files WHERE user_id = ? AND deleted = 0 ORDER BY uploaded_at DESC",
		userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get files", "files": []interface{}{}})
		return
	}
	defer rows.Close()

	var files []models.File
	for rows.Next() {
		var f models.File
		if err := rows.Scan(&f.ID, &f.Filename, &f.FileType, &f.FileSize, &f.UploadedAt); err != nil {
			continue
		}
		files = append(files, f)
	}

	// Всегда возвращаем массив, даже если он пустой
	if files == nil {
		files = []models.File{}
	}

	c.JSON(http.StatusOK, gin.H{"files": files})
}

// DeleteFile - мягкое удаление файла (soft delete)
func (h *Handler) DeleteFile(c *gin.Context) {
	userID := c.GetString("user_id")
	fileID := c.Param("id")

	// Проверяем существование файла
	var exists bool
	err := h.db.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM files WHERE id = ? AND user_id = ?)",
		fileID, userID,
	).Scan(&exists)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}

	// Мягкое удаление - помечаем как удаленный, но не удаляем из БД и с диска
	// Также удаляем описание изображения (image_description), так как файл больше не нужен
	_, err = h.db.Exec("UPDATE files SET deleted = 1, image_description = NULL WHERE id = ? AND user_id = ?", fileID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete file"})
		return
	}

	fmt.Printf("DEBUG: [УДАЛЕНИЕ] Файл %s удален, описание изображения также удалено\n", fileID)
	c.JSON(http.StatusOK, gin.H{"message": "File deleted successfully"})
}

// CreateChat - создание нового чата
func (h *Handler) CreateChat(c *gin.Context) {
	userID := c.GetString("user_id")

	var req models.CreateChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Если title не указан, используем дефолтное название
		req.Title = "Новый чат"
	}

	chatID := uuid.New().String()
	now := time.Now()

	_, err := h.db.Exec(
		"INSERT INTO chats (id, user_id, title, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		chatID, userID, req.Title, now, now,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create chat"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":         chatID,
		"title":      req.Title,
		"created_at": now,
		"updated_at": now,
	})
}

// GetChats - получение списка чатов пользователя
func (h *Handler) GetChats(c *gin.Context) {
	userID := c.GetString("user_id")

	rows, err := h.db.Query(
		"SELECT id, title, created_at, updated_at FROM chats WHERE user_id = ? ORDER BY updated_at DESC",
		userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get chats", "chats": []interface{}{}})
		return
	}
	defer rows.Close()

	var chats []models.Chat
	for rows.Next() {
		var chat models.Chat
		if err := rows.Scan(&chat.ID, &chat.Title, &chat.CreatedAt, &chat.UpdatedAt); err != nil {
			continue
		}
		chat.UserID = userID
		chats = append(chats, chat)
	}

	if chats == nil {
		chats = []models.Chat{}
	}

	c.JSON(http.StatusOK, gin.H{"chats": chats})
}

// DeleteChat - удаление чата
func (h *Handler) DeleteChat(c *gin.Context) {
	userID := c.GetString("user_id")
	chatID := c.Param("id")

	// Проверяем, что чат принадлежит пользователю
	var exists bool
	err := h.db.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM chats WHERE id = ? AND user_id = ?)",
		chatID, userID,
	).Scan(&exists)

	if err != nil || !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Chat not found"})
		return
	}

	// Удаление чата (сообщения удалятся каскадно)
	_, err = h.db.Exec("DELETE FROM chats WHERE id = ? AND user_id = ?", chatID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete chat"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Chat deleted successfully"})
}

// SendMessage - отправка сообщения в чат
func (h *Handler) SendMessage(c *gin.Context) {
	userID := c.GetString("user_id")

	var req models.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Если chat_id не указан, создаем новый чат
	var chatID string
	if req.ChatID == "" {
		chatID = uuid.New().String()
		now := time.Now()
		// Генерируем название чата из первого сообщения
		title := req.Message
		if len(title) > 50 {
			title = title[:50] + "..."
		}
		_, err := h.db.Exec(
			"INSERT INTO chats (id, user_id, title, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
			chatID, userID, title, now, now,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create chat"})
			return
		}
	} else {
		chatID = req.ChatID
		// Проверяем, что чат принадлежит пользователю
		var exists bool
		err := h.db.QueryRow(
			"SELECT EXISTS(SELECT 1 FROM chats WHERE id = ? AND user_id = ?)",
			chatID, userID,
		).Scan(&exists)
		if err != nil || !exists {
			c.JSON(http.StatusNotFound, gin.H{"error": "Chat not found"})
			return
		}
		// Обновляем updated_at
		h.db.Exec("UPDATE chats SET updated_at = ? WHERE id = ?", time.Now(), chatID)
	}

	// Получение данных пользователя
	var username, businessName, specialization string
	err := h.db.QueryRow("SELECT username, business_name, specialization FROM users WHERE id = ?", userID).Scan(&username, &businessName, &specialization)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user data"})
		return
	}

	// Получение всех файлов пользователя
	files, err := h.getUserFiles(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user files"})
		return
	}

	// Проверка на нецензурную лексику (цензор)
	if ai.ContainsProfanity(req.Message) {
		fmt.Printf("DEBUG: [ЦЕНЗОР] Обнаружена нецензурная лексика в сообщении, блокирую\n")
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Ваше сообщение содержит нецензурную лексику. Пожалуйста, переформулируйте вопрос в вежливой форме.",
		})
		return
	}

	// Получение истории чата для контекста
	history, err := h.getChatHistory(chatID)
	if err != nil {
		// Если ошибка получения истории, продолжаем без неё
		history = []models.Message{}
		fmt.Printf("Предупреждение: не удалось получить историю чата: %v\n", err)
	}

	// Генерация ответа через AI с учетом истории
	response, err := ai.GenerateResponse(req.Message, req.Category, username, businessName, specialization, files, history)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate response"})
		return
	}

	// Сохранение сообщения в БД
	messageID := uuid.New().String()
	_, err = h.db.Exec(
		"INSERT INTO messages (id, chat_id, user_id, message, response, category) VALUES (?, ?, ?, ?, ?, ?)",
		messageID, chatID, userID, req.Message, response, req.Category,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save message"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":         messageID,
		"chat_id":    chatID,
		"message":    req.Message,
		"response":   response,
		"category":   req.Category,
		"created_at": time.Now(),
	})
}

// GetUser - получение информации о текущем пользователе
func (h *Handler) GetUser(c *gin.Context) {
	userID := c.GetString("user_id")

	var user models.User
	err := h.db.QueryRow(
		"SELECT id, login, username, business_name, specialization, avatar_path, created_at FROM users WHERE id = ?",
		userID,
	).Scan(&user.ID, &user.Login, &user.Username, &user.BusinessName, &user.Specialization, &user.AvatarPath, &user.CreatedAt)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Получение статистики (только не удаленные файлы)
	var fileCount int
	h.db.QueryRow("SELECT COUNT(*) FROM files WHERE user_id = ? AND deleted = 0", userID).Scan(&fileCount)

	var messageCount int
	h.db.QueryRow("SELECT COUNT(*) FROM messages WHERE user_id = ?", userID).Scan(&messageCount)

	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":             user.ID,
			"login":          user.Login,
			"username":       user.Username,
			"business_name":  user.BusinessName,
			"specialization": user.Specialization,
			"avatar_path":   user.AvatarPath,
			"created_at":     user.CreatedAt,
		},
		"stats": gin.H{
			"files_count":    fileCount,
			"messages_count": messageCount,
		},
	})
}

// UpdateProfile - обновление профиля пользователя
func (h *Handler) UpdateProfile(c *gin.Context) {
	userID := c.GetString("user_id")

	var req models.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Обновление данных пользователя (login не меняется)
	_, err := h.db.Exec(
		"UPDATE users SET username = ?, business_name = ?, specialization = ? WHERE id = ?",
		req.Username, req.BusinessName, req.Specialization, userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
		return
	}

	// Получаем обновленные данные
	var user models.User
	err = h.db.QueryRow(
		"SELECT id, login, username, business_name, specialization, avatar_path, created_at FROM users WHERE id = ?",
		userID,
	).Scan(&user.ID, &user.Login, &user.Username, &user.BusinessName, &user.Specialization, &user.AvatarPath, &user.CreatedAt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get updated user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Profile updated successfully",
		"user": gin.H{
			"id":             user.ID,
			"login":          user.Login,
			"username":       user.Username,
			"business_name":  user.BusinessName,
			"specialization": user.Specialization,
			"avatar_path":    user.AvatarPath,
			"created_at":     user.CreatedAt,
		},
	})
}

// ChangePassword - смена пароля
func (h *Handler) ChangePassword(c *gin.Context) {
	userID := c.GetString("user_id")

	var req models.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Получаем текущий пароль
	var currentPasswordHash string
	err := h.db.QueryRow("SELECT password_hash FROM users WHERE id = ?", userID).Scan(&currentPasswordHash)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Проверяем старый пароль
	if err := bcrypt.CompareHashAndPassword([]byte(currentPasswordHash), []byte(req.OldPassword)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid old password"})
		return
	}

	// Хешируем новый пароль
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	// Обновляем пароль
	_, err = h.db.Exec("UPDATE users SET password_hash = ? WHERE id = ?", string(hashedPassword), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password changed successfully"})
}

// UploadAvatar - загрузка аватара пользователя
func (h *Handler) UploadAvatar(c *gin.Context) {
	userID := c.GetString("user_id")

	// Получаем файл
	file, err := c.FormFile("avatar")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file provided"})
		return
	}

	// Проверяем тип файла (только изображения)
	allowedTypes := map[string]bool{
		"image/jpeg": true,
		"image/jpg":  true,
		"image/png":  true,
		"image/gif":  true,
		"image/webp": true,
	}

	if !allowedTypes[file.Header.Get("Content-Type")] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file type. Only images are allowed"})
		return
	}

	// Проверяем размер файла (максимум 5MB)
	if file.Size > 5*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File size exceeds 5MB"})
		return
	}

	// Создаем директорию для аватаров если её нет
	uploadsBaseDir := os.Getenv("UPLOADS_DIR")
	if uploadsBaseDir == "" {
		uploadsBaseDir = "uploads"
	}
	avatarDir := filepath.Join(uploadsBaseDir, "avatars", userID)
	if err := os.MkdirAll(avatarDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create directory"})
		return
	}

	// Генерируем уникальное имя файла
	fileExt := filepath.Ext(file.Filename)
	avatarID := uuid.New().String()
	avatarPath := filepath.Join(avatarDir, avatarID+fileExt)

	// Сохраняем файл
	if err := c.SaveUploadedFile(file, avatarPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	// Получаем старый путь аватара для удаления
	var oldAvatarPath string
	h.db.QueryRow("SELECT avatar_path FROM users WHERE id = ?", userID).Scan(&oldAvatarPath)

	// Обновляем путь к аватару в БД
	relativePath := filepath.Join("avatars", userID, avatarID+fileExt)
	_, err = h.db.Exec("UPDATE users SET avatar_path = ? WHERE id = ?", relativePath, userID)
	if err != nil {
		// Если не удалось обновить БД, удаляем загруженный файл
		os.Remove(avatarPath)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update avatar path"})
		return
	}

	// Удаляем старый аватар если он был
	if oldAvatarPath != "" {
		uploadsBaseDir := os.Getenv("UPLOADS_DIR")
		if uploadsBaseDir == "" {
			uploadsBaseDir = "uploads"
		}
		oldFullPath := filepath.Join(uploadsBaseDir, oldAvatarPath)
		os.Remove(oldFullPath)
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "Avatar uploaded successfully",
		"avatar_path": relativePath,
	})
}

// GetChatHistory - получение истории конкретного чата
func (h *Handler) GetChatHistory(c *gin.Context) {
	userID := c.GetString("user_id")
	chatID := c.Param("chatId")

	// Проверяем, что чат принадлежит пользователю
	var exists bool
	err := h.db.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM chats WHERE id = ? AND user_id = ?)",
		chatID, userID,
	).Scan(&exists)

	if err != nil || !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Chat not found", "messages": []interface{}{}})
		return
	}

	rows, err := h.db.Query(
		"SELECT id, message, response, category, created_at FROM messages WHERE chat_id = ? ORDER BY created_at ASC",
		chatID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get chat history", "messages": []interface{}{}})
		return
	}
	defer rows.Close()

	var messages []models.Message
	for rows.Next() {
		var m models.Message
		if err := rows.Scan(&m.ID, &m.Message, &m.Response, &m.Category, &m.CreatedAt); err != nil {
			continue
		}
		m.ChatID = chatID
		messages = append(messages, m)
	}

	// Всегда возвращаем массив, даже если он пустой
	if messages == nil {
		messages = []models.Message{}
	}

	c.JSON(http.StatusOK, gin.H{"messages": messages})
}

// ExportChatHistory - экспорт истории чата в различных форматах
func (h *Handler) ExportChatHistory(c *gin.Context) {
	userID := c.GetString("user_id")
	chatID := c.Param("chatId")
	format := c.DefaultQuery("format", "json") // json, txt, csv

	// Проверяем, что чат принадлежит пользователю
	var exists bool
	err := h.db.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM chats WHERE id = ? AND user_id = ?)",
		chatID, userID,
	).Scan(&exists)

	if err != nil || !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Chat not found"})
		return
	}

	// Получаем историю чата
	messages, err := h.getChatHistory(chatID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get chat history"})
		return
	}

	// Получаем информацию о чате
	var chatTitle string
	var chatCreatedAt time.Time
	h.db.QueryRow("SELECT title, created_at FROM chats WHERE id = ?", chatID).Scan(&chatTitle, &chatCreatedAt)

	// Формируем экспорт в зависимости от формата
	switch format {
	case "txt":
		var exportText strings.Builder
		exportText.WriteString(fmt.Sprintf("История чата: %s\n", chatTitle))
		exportText.WriteString(fmt.Sprintf("Создан: %s\n", chatCreatedAt.Format("2006-01-02 15:04:05")))
		exportText.WriteString(fmt.Sprintf("Всего сообщений: %d\n\n", len(messages)))
		exportText.WriteString(strings.Repeat("=", 60) + "\n\n")

		for i, msg := range messages {
			exportText.WriteString(fmt.Sprintf("[Сообщение %d]\n", i+1))
			exportText.WriteString(fmt.Sprintf("Дата: %s\n", msg.CreatedAt.Format("2006-01-02 15:04:05")))
			if msg.Category != "" {
				exportText.WriteString(fmt.Sprintf("Категория: %s\n", msg.Category))
			}
			exportText.WriteString(fmt.Sprintf("Пользователь: %s\n", msg.Message))
			exportText.WriteString(fmt.Sprintf("Ассистент: %s\n", msg.Response))
			exportText.WriteString("\n" + strings.Repeat("-", 60) + "\n\n")
		}

		c.Header("Content-Type", "text/plain; charset=utf-8")
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=chat_%s_%s.txt", chatID[:8], time.Now().Format("20060102")))
		c.String(http.StatusOK, exportText.String())

	case "csv":
		var csvData strings.Builder
		csvData.WriteString("Дата,Категория,Пользователь,Ассистент\n")
		for _, msg := range messages {
			date := msg.CreatedAt.Format("2006-01-02 15:04:05")
			category := msg.Category
			if category == "" {
				category = "Общий"
			}
			// Экранируем кавычки и запятые в CSV
			userMsg := strings.ReplaceAll(msg.Message, `"`, `""`)
			userMsg = strings.ReplaceAll(userMsg, "\n", " ")
			assistantMsg := strings.ReplaceAll(msg.Response, `"`, `""`)
			assistantMsg = strings.ReplaceAll(assistantMsg, "\n", " ")
			csvData.WriteString(fmt.Sprintf(`"%s","%s","%s","%s"`+"\n", date, category, userMsg, assistantMsg))
		}

		c.Header("Content-Type", "text/csv; charset=utf-8")
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=chat_%s_%s.csv", chatID[:8], time.Now().Format("20060102")))
		c.String(http.StatusOK, csvData.String())

	default: // json
		exportData := gin.H{
			"chat_id":    chatID,
			"chat_title": chatTitle,
			"created_at": chatCreatedAt,
			"exported_at": time.Now(),
			"messages_count": len(messages),
			"messages": messages,
		}

		c.Header("Content-Type", "application/json; charset=utf-8")
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=chat_%s_%s.json", chatID[:8], time.Now().Format("20060102")))
		c.JSON(http.StatusOK, exportData)
	}
}

// UpdateMessage - редактирование сообщения
func (h *Handler) UpdateMessage(c *gin.Context) {
	userID := c.GetString("user_id")
	messageID := c.Param("id")

	var req struct {
		Message  *string `json:"message"`
		Response *string `json:"response"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Проверяем, что сообщение принадлежит пользователю
	var msgUserID string
	err := h.db.QueryRow("SELECT user_id FROM messages WHERE id = ?", messageID).Scan(&msgUserID)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Message not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	if msgUserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "You don't have permission to edit this message"})
		return
	}

	// Обновляем сообщение
	updates := []string{}
	args := []interface{}{}

	if req.Message != nil {
		updates = append(updates, "message = ?")
		args = append(args, *req.Message)
	}
	if req.Response != nil {
		updates = append(updates, "response = ?")
		args = append(args, *req.Response)
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No fields to update"})
		return
	}

	args = append(args, messageID)
	query := fmt.Sprintf("UPDATE messages SET %s WHERE id = ?", strings.Join(updates, ", "))
	_, err = h.db.Exec(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update message"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Message updated successfully"})
}

// Вспомогательные функции

func (h *Handler) getChatHistory(chatID string) ([]models.Message, error) {
	rows, err := h.db.Query(
		"SELECT id, message, response, category, created_at FROM messages WHERE chat_id = ? ORDER BY created_at ASC",
		chatID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []models.Message
	for rows.Next() {
		var m models.Message
		if err := rows.Scan(&m.ID, &m.Message, &m.Response, &m.Category, &m.CreatedAt); err != nil {
			continue
		}
		m.ChatID = chatID
		messages = append(messages, m)
	}

	return messages, nil
}

func (h *Handler) getUserFiles(userID string) ([]models.File, error) {
	// Получаем только АКТИВНЫЕ (не удаленные) файлы пользователя
	// Сортируем по дате загрузки - последние загруженные первыми
	// Бот использует только файлы, которые загружены на данный момент
	rows, err := h.db.Query(
		"SELECT id, filename, file_path, file_type, COALESCE(deleted, 0) as deleted, COALESCE(image_description, '') as image_description, uploaded_at FROM files WHERE user_id = ? AND COALESCE(deleted, 0) = 0 ORDER BY uploaded_at DESC",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []models.File
	imageCount := 0
	imageWithDescCount := 0
	for rows.Next() {
		var f models.File
		if err := rows.Scan(&f.ID, &f.Filename, &f.FilePath, &f.FileType, &f.Deleted, &f.ImageDescription, &f.UploadedAt); err != nil {
			continue
		}
		
		// Логируем изображения
		ext := strings.ToLower(f.FileType)
		if ext == "jpg" || ext == "jpeg" || ext == "png" || ext == "gif" || ext == "bmp" {
			imageCount++
			if f.ImageDescription != "" {
				imageWithDescCount++
				fmt.Printf("DEBUG: [getUserFiles] Найдено изображение %d: %s с описанием (длина: %d символов)\n", 
					imageCount, f.Filename, len(f.ImageDescription))
			} else {
				fmt.Printf("DEBUG: [getUserFiles] Найдено изображение %d: %s БЕЗ описания\n", imageCount, f.Filename)
			}
		}
		
		files = append(files, f)
	}
	
	if imageCount > 0 {
		fmt.Printf("DEBUG: [getUserFiles] Всего изображений: %d, с описаниями: %d\n", imageCount, imageWithDescCount)
	}
	
	return files, nil
}

// GetCensorWords - получение списка слов, на которые реагирует цензор (для демонстрации)
func (h *Handler) GetCensorWords(c *gin.Context) {
	words := ai.GetProfanityWords()
	c.JSON(http.StatusOK, gin.H{
		"words": words,
		"count": len(words),
		"description": "Список слов и выражений, на которые реагирует цензор модуль",
	})
}

func generateToken(userID, username string) string {
	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"exp":      time.Now().Add(time.Hour * 24 * 7).Unix(), // 7 дней
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte("alfa-hack-secret-key")) // В продакшене использовать переменную окружения
	return tokenString
}

