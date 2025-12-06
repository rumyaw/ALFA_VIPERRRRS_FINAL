package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

func TestAuthMiddleware(t *testing.T) {
	// Устанавливаем Gin в тестовый режим
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		authHeader     string
		expectedStatus int
		expectedError  string
		setupToken     func() string
	}{
		{
			name:           "Отсутствует заголовок Authorization",
			authHeader:     "",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "Authorization header required",
		},
		{
			name:           "Неправильный формат заголовка",
			authHeader:     "InvalidFormat token123",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "Invalid authorization header format",
		},
		{
			name:           "Отсутствует токен в заголовке",
			authHeader:     "Bearer",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "Invalid authorization header format",
		},
		{
			name:           "Невалидный токен",
			authHeader:     "Bearer invalid-token",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "Invalid token",
		},
		{
			name:           "Валидный токен",
			authHeader:     "",
			expectedStatus: http.StatusOK,
			setupToken: func() string {
				claims := jwt.MapClaims{
					"user_id":  "test-user-id",
					"username": "testuser",
				}
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
				tokenString, _ := token.SignedString([]byte("alfa-hack-secret-key"))
				return tokenString
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Создаем тестовый запрос
			req, _ := http.NewRequest("GET", "/test", nil)
			
			// Устанавливаем заголовок Authorization
			if tt.setupToken != nil {
				token := tt.setupToken()
				req.Header.Set("Authorization", "Bearer "+token)
			} else if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			// Создаем тестовый ответ
			w := httptest.NewRecorder()

			// Создаем Gin контекст
			c, _ := gin.CreateTestContext(w)
			c.Request = req

			// Создаем handler (без базы данных для middleware)
			handler := &Handler{}

			// Создаем middleware
			middleware := handler.AuthMiddleware()

			// Добавляем тестовый обработчик, который должен быть вызван при успешной аутентификации
			middleware(c)

			// Проверяем результат
			if tt.expectedStatus == http.StatusOK {
				// Проверяем, что user_id установлен в контексте
				userID, exists := c.Get("user_id")
				assert.True(t, exists, "user_id должен быть установлен в контексте")
				assert.Equal(t, "test-user-id", userID)
			} else {
				// Проверяем статус код и сообщение об ошибке
				assert.Equal(t, tt.expectedStatus, w.Code)
				if tt.expectedError != "" {
					assert.Contains(t, w.Body.String(), tt.expectedError)
				}
			}
		})
	}
}

func TestAuthMiddleware_ValidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Создаем валидный токен
	claims := jwt.MapClaims{
		"user_id":  "test-user-123",
		"username": "testuser",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte("alfa-hack-secret-key"))

	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler := &Handler{}
	middleware := handler.AuthMiddleware()

	// Оборачиваем middleware в полноценный маршрут, чтобы корректно отработала цепочка обработчиков
	r := gin.New()
	r.GET("/test", middleware, func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "user_id not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"user_id": userID})
	})

	r.ServeHTTP(w, req)

	// Проверяем, что запрос прошел успешно
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "test-user-123")
}

func TestAuthMiddleware_InvalidTokenClaims(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Создаем токен без user_id в claims
	claims := jwt.MapClaims{
		"username": "testuser",
		// user_id отсутствует
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte("alfa-hack-secret-key"))

	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler := &Handler{}
	middleware := handler.AuthMiddleware()

	middleware(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "Invalid user ID in token")
}

func TestAuthMiddleware_ExpiredToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Создаем токен с неправильным секретным ключом
	claims := jwt.MapClaims{
		"user_id":  "test-user-id",
		"username": "testuser",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// Используем неправильный секретный ключ
	tokenString, _ := token.SignedString([]byte("wrong-secret-key"))

	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler := &Handler{}
	middleware := handler.AuthMiddleware()

	middleware(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "Invalid token")
}


