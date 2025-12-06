package api

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"alfa-hack-backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

// setupIntegrationTestDB создает тестовую базу данных для интеграционных тестов
func setupIntegrationTestDB(t *testing.T) *sql.DB {
	db := setupTestDB(t)
	return db
}

// TestFullAuthFlow тестирует полный цикл аутентификации
func TestFullAuthFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := setupIntegrationTestDB(t)
	defer cleanupTestDB(t, db)

	handler := NewHandler(db)

	// 1. Регистрация нового пользователя
	registerReq := models.RegisterRequest{
		Login:          "integrationuser",
		Username:       "Integration User",
		Password:       "password123",
		BusinessName:   "Integration Business",
		Specialization: "Integration Test",
	}

	jsonData, _ := json.Marshal(registerReq)
	req, _ := http.NewRequest("POST", "/api/register", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.Register(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var registerResp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &registerResp)
	token := registerResp["token"].(string)

	// 2. Использование токена для доступа к защищенному endpoint
	// Создаем запрос к защищенному endpoint
	req, _ = http.NewRequest("GET", "/api/user", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request = req

	// Применяем middleware
	middleware := handler.AuthMiddleware()
	middleware(c)

	// Проверяем, что user_id установлен в контексте
	userID, exists := c.Get("user_id")
	assert.True(t, exists, "user_id должен быть установлен после успешной аутентификации")
	assert.NotEmpty(t, userID)
}

// TestProtectedEndpointAccess тестирует доступ к защищенным endpoints
func TestProtectedEndpointAccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := setupIntegrationTestDB(t)
	defer cleanupTestDB(t, db)

	handler := NewHandler(db)

	// Создаем пользователя
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	_, err := db.Exec(
		"INSERT INTO users (id, login, username, password_hash, business_name, specialization, avatar_path) VALUES (?, ?, ?, ?, ?, ?, ?)",
		"protected-user-id", "protecteduser", "protecteduser", string(hashedPassword), "Protected Business", "Protected Test", "",
	)
	assert.NoError(t, err)

	// Входим и получаем токен
	loginReq := models.LoginRequest{
		Login:    "protecteduser",
		Password: "password123",
	}

	jsonData, _ := json.Marshal(loginReq)
	req, _ := http.NewRequest("POST", "/api/login", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.Login(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var loginResp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &loginResp)
	token := loginResp["token"].(string)

	// Тестируем доступ с валидным токеном
	req, _ = http.NewRequest("GET", "/api/files", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request = req

	middleware := handler.AuthMiddleware()
	middleware(c)

	// Проверяем, что middleware пропустил запрос
	userID, exists := c.Get("user_id")
	assert.True(t, exists)
	assert.Equal(t, "protected-user-id", userID)

	// Тестируем доступ без токена
	req, _ = http.NewRequest("GET", "/api/files", nil)

	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request = req

	middleware(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// TestMultipleUsers тестирует работу с несколькими пользователями
func TestMultipleUsers(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := setupIntegrationTestDB(t)
	defer cleanupTestDB(t, db)

	handler := NewHandler(db)

	// Регистрируем первого пользователя
	user1Req := models.RegisterRequest{
		Login:          "user1",
		Username:       "User 1",
		Password:       "password1",
		BusinessName:   "Business 1",
		Specialization: "Specialization 1",
	}

	jsonData, _ := json.Marshal(user1Req)
	req, _ := http.NewRequest("POST", "/api/register", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.Register(c)
	assert.Equal(t, http.StatusOK, w.Code)

	// Регистрируем второго пользователя
	user2Req := models.RegisterRequest{
		Login:          "user2",
		Username:       "User 2",
		Password:       "password2",
		BusinessName:   "Business 2",
		Specialization: "Specialization 2",
	}

	jsonData, _ = json.Marshal(user2Req)
	req, _ = http.NewRequest("POST", "/api/register", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request = req

	handler.Register(c)
	assert.Equal(t, http.StatusOK, w.Code)

	// Проверяем, что оба пользователя могут войти
	login1Req := models.LoginRequest{
		Login:    "user1",
		Password: "password1",
	}

	jsonData, _ = json.Marshal(login1Req)
	req, _ = http.NewRequest("POST", "/api/login", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request = req

	handler.Login(c)
	assert.Equal(t, http.StatusOK, w.Code)

	login2Req := models.LoginRequest{
		Login:    "user2",
		Password: "password2",
	}

	jsonData, _ = json.Marshal(login2Req)
	req, _ = http.NewRequest("POST", "/api/login", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request = req

	handler.Login(c)
	assert.Equal(t, http.StatusOK, w.Code)
}


