package api

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"alfa-hack-backend/internal/database"
	"alfa-hack-backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

// setupTestDB создает тестовую базу данных в памяти
func setupTestDB(t *testing.T) *sql.DB {
	// Используем in-memory базу данных для тестов
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}

	// Создаем таблицы
	if err := database.CreateTables(db); err != nil {
		t.Fatalf("Failed to create tables: %v", err)
	}

	return db
}

// cleanupTestDB закрывает тестовую базу данных
func cleanupTestDB(t *testing.T, db *sql.DB) {
	if err := db.Close(); err != nil {
		t.Errorf("Failed to close test database: %v", err)
	}
}

func TestRegister(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		request        models.RegisterRequest
		expectedStatus int
		expectedError  string
		setupDB        func(*sql.DB) error
	}{
		{
			name: "Успешная регистрация",
			request: models.RegisterRequest{
				Login:          "testuser",
				Username:       "Test User",
				Password:       "password123",
				BusinessName:   "Test Business",
				Specialization: "Test Specialization",
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Пользователь уже существует",
			request: models.RegisterRequest{
				Login:          "existinguser",
				Username:       "Existing User",
				Password:       "password123",
				BusinessName:   "Test Business",
				Specialization: "Test Specialization",
			},
			expectedStatus: http.StatusConflict,
			expectedError:  "Login already exists",
			setupDB: func(db *sql.DB) error {
				hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
				_, err := db.Exec(
					"INSERT INTO users (id, login, username, password_hash, business_name, specialization, avatar_path) VALUES (?, ?, ?, ?, ?, ?, ?)",
					"existing-user-id", "existinguser", "Existing User", string(hashedPassword), "Existing Business", "Existing Specialization", "",
				)
				return err
			},
		},
		{
			name: "Отсутствует обязательное поле",
			request: models.RegisterRequest{
				Login:          "",
				Username:       "Test User",
				Password:       "password123",
				BusinessName:   "Test Business",
				Specialization: "Test Specialization",
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Пароль слишком короткий",
			request: models.RegisterRequest{
				Login:          "testuser",
				Username:       "Test User",
				Password:       "12345", // меньше 6 символов
				BusinessName:   "Test Business",
				Specialization: "Test Specialization",
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := setupTestDB(t)
			defer cleanupTestDB(t, db)

			if tt.setupDB != nil {
				if err := tt.setupDB(db); err != nil {
					t.Fatalf("Failed to setup test database: %v", err)
				}
			}

			handler := NewHandler(db)

			// Создаем JSON тело запроса
			jsonData, _ := json.Marshal(tt.request)
			req, _ := http.NewRequest("POST", "/api/register", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = req

			handler.Register(c)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Contains(t, response["error"], tt.expectedError)
			}

			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.NotEmpty(t, response["token"])
				assert.NotEmpty(t, response["user"])
			}
		})
	}
}

func TestLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		request        models.LoginRequest
		expectedStatus int
		expectedError  string
		setupDB        func(*sql.DB) error
	}{
		{
			name: "Успешный вход",
			request: models.LoginRequest{
				Login:    "testuser",
				Password: "password123",
			},
			expectedStatus: http.StatusOK,
			setupDB: func(db *sql.DB) error {
				hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
				_, err := db.Exec(
					"INSERT INTO users (id, login, username, password_hash, business_name, specialization, avatar_path) VALUES (?, ?, ?, ?, ?, ?, ?)",
					"test-user-id", "testuser", "testuser", string(hashedPassword), "Test Business", "Test Specialization", "",
				)
				return err
			},
		},
		{
			name: "Неверный пароль",
			request: models.LoginRequest{
				Login:    "testuser",
				Password: "wrongpassword",
			},
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "Invalid credentials",
			setupDB: func(db *sql.DB) error {
				hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
				_, err := db.Exec(
					"INSERT INTO users (id, login, username, password_hash, business_name, specialization, avatar_path) VALUES (?, ?, ?, ?, ?, ?, ?)",
					"test-user-id", "testuser", "testuser", string(hashedPassword), "Test Business", "Test Specialization", "",
				)
				return err
			},
		},
		{
			name: "Пользователь не существует",
			request: models.LoginRequest{
				Login:    "nonexistent",
				Password: "password123",
			},
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "Invalid credentials",
		},
		{
			name: "Отсутствует обязательное поле",
			request: models.LoginRequest{
				Login:    "",
				Password: "password123",
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := setupTestDB(t)
			defer cleanupTestDB(t, db)

			if tt.setupDB != nil {
				if err := tt.setupDB(db); err != nil {
					t.Fatalf("Failed to setup test database: %v", err)
				}
			}

			handler := NewHandler(db)

			jsonData, _ := json.Marshal(tt.request)
			req, _ := http.NewRequest("POST", "/api/login", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = req

			handler.Login(c)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Contains(t, response["error"], tt.expectedError)
			}

			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.NotEmpty(t, response["token"])
				assert.NotEmpty(t, response["user"])
			}
		})
	}
}

func TestGenerateToken(t *testing.T) {
	userID := "test-user-id"
	username := "testuser"

	token := generateToken(userID, username)

	// Проверяем, что токен не пустой
	assert.NotEmpty(t, token)

	// Проверяем, что токен можно распарсить
	// (это делается в AuthMiddleware, но мы можем проверить здесь)
	// Для полной проверки нужно было бы использовать jwt.Parse, но это уже проверяется в auth_test.go
}

// Интеграционный тест: регистрация и последующий вход
func TestRegisterAndLoginFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db := setupTestDB(t)
	defer cleanupTestDB(t, db)

	handler := NewHandler(db)

	// Шаг 1: Регистрация
	registerRequest := models.RegisterRequest{
		Login:          "newuser",
		Username:       "New User",
		Password:       "password123",
		BusinessName:   "New Business",
		Specialization: "New Specialization",
	}

	jsonData, _ := json.Marshal(registerRequest)
	req, _ := http.NewRequest("POST", "/api/register", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.Register(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var registerResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &registerResponse)
	registerToken := registerResponse["token"].(string)
	assert.NotEmpty(t, registerToken)

	// Шаг 2: Вход с теми же учетными данными
	loginRequest := models.LoginRequest{
		Login:    "newuser",
		Password: "password123",
	}

	jsonData, _ = json.Marshal(loginRequest)
	req, _ = http.NewRequest("POST", "/api/login", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request = req

	handler.Login(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var loginResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &loginResponse)
	loginToken := loginResponse["token"].(string)
	assert.NotEmpty(t, loginToken)

	// Токены могут быть разными (так как генерируются заново)
	// но оба должны быть валидными
	// Примечание: токены могут быть одинаковыми если генерируются в одну секунду,
	// но это не критично - важно что оба валидны
	assert.NotEmpty(t, registerToken)
	assert.NotEmpty(t, loginToken)
}


