package ai

import (
	"alfa-hack-backend/internal/models"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// GenerateResponse генерирует ответ на основе сообщения пользователя, категории, специализации и загруженных файлов
func GenerateResponse(message, category, username, businessName, specialization string, files []models.File, history []models.Message) (string, error) {
	// Определяем, является ли это первым сообщением в чате
	isFirstMessage := len(history) == 0
	// Используем локальный Ollama API для генерации ответов
	// В случае ошибки используется fallback на простую логику

	// Файлы уже отфильтрованы на уровне БД - получаем только активные (не удаленные)
	// Все файлы в списке files уже активные и отсортированы по дате (последние первыми)
	activeFiles := files

	// Чтение содержимого из активных файлов
	fileContents := make([]string, 0)
	totalContentSize := 0
	maxContentSize := 80000 // Ограничиваем общий размер содержимого файлов (80KB)

	for _, file := range activeFiles {
		content, err := ReadFileContent(file.FilePath, file.FileType, file.Filename)
		if err != nil {
			// Логируем ошибку, но продолжаем работу
			fmt.Printf("Ошибка чтения файла %s (тип: %s): %v\n", file.FilePath, file.FileType, err)
			continue
		}
		if len(content) > 0 {
			// Проверяем общий размер - если превышает лимит, обрезаем
			if totalContentSize+len(content) > maxContentSize {
				remaining := maxContentSize - totalContentSize
				if remaining > 1000 { // Оставляем хотя бы 1KB для последнего файла
					content = content[:remaining] + "\n\n[... содержимое обрезано из-за размера ...]"
					fileInfo := fmt.Sprintf("Файл: %s (тип: %s)\n%s", file.Filename, file.FileType, content)
					fileContents = append(fileContents, fileInfo)
				}
				break
			}
			// Добавляем информацию о типе файла
			fileInfo := fmt.Sprintf("Файл: %s (тип: %s)\n%s", file.Filename, file.FileType, content)
			fileContents = append(fileContents, fileInfo)
			totalContentSize += len(content)
		}
	}

	fmt.Printf("Активных файлов (не удаленных): %d, Прочитано содержимого: %d (размер: %d байт)\n",
		len(activeFiles), len(fileContents), totalContentSize)

	// Логируем порядок обработки файлов (последние загруженные первыми)
	if len(activeFiles) > 0 {
		fmt.Printf("DEBUG: Порядок обработки файлов (последние загруженные первыми):\n")
		for i, f := range activeFiles {
			if i < 5 { // Показываем первые 5 для краткости
				fmt.Printf("  %d. %s (тип: %s, загружен: %s)\n", i+1, f.Filename, f.FileType, f.UploadedAt.Format("2006-01-02 15:04:05"))
			}
		}
		if len(activeFiles) > 5 {
			fmt.Printf("  ... и еще %d файлов\n", len(activeFiles)-5)
		}
	} else {
		fmt.Printf("DEBUG: Нет активных файлов для обработки\n")
	}

	// Добавляем описания изображений в fileContents (если есть)
	// Описания уже сохранены в БД при загрузке изображений через llama3.2-vision:11b
	// Эти описания передаются основной модели (akdengi/saiga-llama3-8b:latest) как текст
	imageCount := 0
	for _, file := range activeFiles {
		ext := strings.ToLower(file.FileType)
		if ext == "jpg" || ext == "jpeg" || ext == "png" || ext == "gif" || ext == "bmp" {
			if file.ImageDescription != "" {
				// Добавляем описание изображения в содержимое файлов
				// Это описание было создано llama3.2-vision:11b при загрузке и теперь передается основной модели
				imageInfo := fmt.Sprintf("Файл: %s (тип: %s, изображение)\nОписание изображения (создано llama3.2-vision:11b при загрузке):\n%s",
					file.Filename, file.FileType, file.ImageDescription)
				fileContents = append(fileContents, imageInfo)
				imageCount++
				fmt.Printf("DEBUG: [ЧАТ] Добавлено описание изображения %d: %s (длина: %d символов) для передачи основной модели\n",
					imageCount, file.Filename, len(file.ImageDescription))
			} else {
				fmt.Printf("WARNING: [ЧАТ] Изображение %s найдено, но описание отсутствует (пустое)\n", file.Filename)
			}
		}
	}
	if imageCount > 0 {
		fmt.Printf("DEBUG: [ЧАТ] Всего описаний изображений добавлено: %d из %d активных файлов\n", imageCount, len(activeFiles))
	}

	// Формирование промпта (всегда используем основную модель)
	prompt := buildPrompt(message, category, username, businessName, specialization, fileContents, false, isFirstMessage, len(history))

	ollamaURLs := getOllamaURLs()

	// ВСЕГДА используем основную текстовую модель для ответов в чат
	// llama3.2-vision:11b НЕ используется для ответов в чат, только для описания изображений при загрузке
	textModel := os.Getenv("OLLAMA_TEXT_MODEL")
	if textModel == "" {
		// Для обратной совместимости: если OLLAMA_MODEL задан, используем его как текстовую
		if legacy := os.Getenv("OLLAMA_MODEL"); legacy != "" {
			textModel = legacy
		} else {
			textModel = "NoModel"
		}
	}

	modelName := textModel
	fmt.Printf("DEBUG: [ЧАТ] Используем Ollama API: %s, модель для ОТВЕТА В ЧАТ: %s\n", strings.Join(ollamaURLs, " | "), modelName)
	fmt.Printf("DEBUG: [ЧАТ] ВАЖНО: llama3.2-vision:11b НЕ используется для ответов в чат, только для описания изображений!\n")
	aiResponse, err := callOllamaAPI(prompt, ollamaURLs, modelName, history, nil, false, isFirstMessage)
	if err != nil {
		fmt.Printf("ERROR: Ошибка вызова Ollama API: %v, используем fallback\n", err)
		// Fallback на простую логику
		return generateSimpleResponse(message, category, specialization, fileContents), nil
	}
	if aiResponse != "" {
		fmt.Printf("DEBUG: Получен ответ от Ollama API, длина: %d\n", len(aiResponse))
		return aiResponse, nil
	}
	fmt.Printf("DEBUG: Пустой ответ от API, используем fallback\n")

	// Fallback: простая логика для демо
	return generateSimpleResponse(message, category, specialization, fileContents), nil
}

// DescribeImage описывает изображение через llama3.2-vision:11b
// Эта функция вызывается ТОЛЬКО при загрузке изображения, НЕ для ответов в чат
// Результат сохраняется в БД и передается основной модели как текст
func DescribeImage(imagePath string) (string, error) {
	fmt.Printf("DEBUG: [ОПИСАНИЕ ИЗОБРАЖЕНИЯ] Начинаю описание %s через llama3.2-vision:11b (НЕ для чата!)\n", imagePath)

	// Читаем изображение
	imgData, err := os.ReadFile(imagePath)
	if err != nil {
		return "", fmt.Errorf("не удалось прочитать изображение: %v", err)
	}

	// Конвертируем в base64
	imgBase64 := base64.StdEncoding.EncodeToString(imgData)

	ollamaURLs := getOllamaURLs()

	// Модель для описания изображений
	imageModel := os.Getenv("OLLAMA_IMAGE_MODEL")
	if imageModel == "" {
		imageModel = "llama3.2-vision:11b"
	}

	// Промпт для подробного описания изображения
	// Это описание будет передано основной модели (OLLAMA_TEXT_MODEL), которая не может видеть изображения
	prompt := `Ты - помощник для описания изображений. Твоя задача - максимально подробно описать это изображение для другой AI модели, которая не может видеть изображения.

Опиши ВСЁ что видишь на изображении:

1. ОБЩЕЕ ОПИСАНИЕ:
   - Что изображено на фотографии/изображении (объекты, люди, предметы, документы, экраны)
   - Тип изображения (фотография, скриншот, документ, график, таблица и т.д.)

2. РАСПОЛОЖЕНИЕ И СТРУКТУРА:
   - Как расположены элементы (где что находится: слева, справа, вверху, внизу, по центру)
   - Структура изображения (если это документ - какие разделы, если график - оси и данные)

3. ТЕКСТ И НАДПИСИ:
   - ВСЕ видимые тексты, цифры, надписи (перепиши их ТОЧНО, дословно)
   - Заголовки, подписи, метки
   - Если есть таблицы - перепиши все данные из таблиц

4. ГРАФИКИ И ДИАГРАММЫ:
   - Если есть графики, диаграммы, схемы - опиши их подробно
   - Названия осей, значения, тренды
   - Все данные из графиков

5. ВИЗУАЛЬНЫЕ ДЕТАЛИ:
   - Цвета основных элементов
   - Формы и размеры (если это важно)
   - Стиль оформления

6. ДОПОЛНИТЕЛЬНАЯ ИНФОРМАЦИЯ:
   - Дата, если видна
   - Логотипы, бренды
   - Любые другие важные детали

ВАЖНО: Опиши всё максимально подробно и точно, чтобы другая AI модель могла полностью понять содержимое изображения и ответить на вопросы пользователя о нём.`

	// Формируем сообщение с изображением БЕЗ ИСТОРИИ
	// llama3.2-vision:11b НЕ должна ничего запоминать, только описывать текущее изображение
	messages := []map[string]interface{}{
		{
			"role":    "user",
			"content": prompt,
			"images":  []string{imgBase64},
		},
	}
	fmt.Printf("DEBUG: [ОПИСАНИЕ ИЗОБРАЖЕНИЯ] Отправляю запрос БЕЗ ИСТОРИИ (llama3.2-vision:11b не запоминает ничего)\n")

	// Формат запроса для Ollama API
	payload := map[string]interface{}{
		"model":    imageModel,
		"messages": messages,
		"stream":   false,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("ошибка маршалинга запроса: %v", err)
	}

	var lastErr error
	for _, ollamaURL := range ollamaURLs {
		req, err := http.NewRequest("POST", ollamaURL, bytes.NewBuffer(jsonData))
		if err != nil {
			lastErr = err
			continue
		}

		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{
			Timeout: getOllamaTimeout(),
		}

		fmt.Printf("DEBUG: Отправляю запрос к Ollama API для описания изображения... URL: %s\n", ollamaURL)
		resp, err := client.Do(req)
		if err != nil {
			fmt.Printf("ERROR: Ошибка выполнения запроса к Ollama (%s): %v\n", ollamaURL, err)
			lastErr = err
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			body, _ := io.ReadAll(resp.Body)
			fmt.Printf("ERROR: Ollama вернула статус %d на %s: %s\n", resp.StatusCode, ollamaURL, string(body))
			lastErr = fmt.Errorf("API вернул статус %d: %s", resp.StatusCode, string(body))
			continue
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Printf("ERROR: Ошибка чтения ответа Ollama (%s): %v\n", ollamaURL, err)
			lastErr = err
			continue
		}

		// Парсим ответ Ollama
		var ollamaResponse map[string]interface{}
		if err := json.Unmarshal(body, &ollamaResponse); err != nil {
			fmt.Printf("ERROR: Ошибка парсинга ответа Ollama (%s): %v\n", ollamaURL, err)
			lastErr = err
			continue
		}

		// Извлекаем описание
		if messageObj, ok := ollamaResponse["message"].(map[string]interface{}); ok {
			if content, ok := messageObj["content"].(string); ok {
				fmt.Printf("DEBUG: [ОПИСАНИЕ ИЗОБРАЖЕНИЯ] Получено описание от второй модели, длина: %d символов\n", len(content))
				preview := content
				if len(preview) > 1200 {
					preview = preview[:1200] + "... [обрезано для лога]"
				}
				fmt.Printf("DEBUG_IMG: [ОПИСАНИЕ ИЗОБРАЖЕНИЯ] Текст для сохранения и передачи основной модели: %s\n", preview)
				fmt.Printf("DEBUG: [ОПИСАНИЕ ИЗОБРАЖЕНИЯ] Описание будет сохранено в БД и передано основной модели (akdengi/saiga-llama3-8b:latest)\n")
				return content, nil
			}
		}

		lastErr = fmt.Errorf("не удалось найти описание в ответе API (%s)", ollamaURL)
	}

	if lastErr != nil {
		return "", lastErr
	}

	return "", fmt.Errorf("не удалось получить описание: неизвестная ошибка")
}

func buildPrompt(message, category, username, businessName, specialization string, fileContents []string, hasImages bool, isFirstMessage bool, historyLength int) string {
	var prompt strings.Builder

	// РОЛЬ И СТИЛЬ (кратко, без шума)
	prompt.WriteString("Ты — бизнес-ИИ ассистент Альфа-Банка.\n")
	prompt.WriteString("- Без приветствий и прощаний, отвечай подробно и понятно, как профессиональный наставник\n")
	prompt.WriteString("- Подробно и ясно; при необходимости используй списки.\n")
	prompt.WriteString("- Если не хватает данных, можешь задавать уточняющие вопросы\n")

	if specialization != "" {
		prompt.WriteString(fmt.Sprintf("- Бизнес клиента: %s\n", specialization))
	}
	prompt.WriteString("\n")

	// РАБОТА С ФАЙЛАМИ
	if len(fileContents) > 0 {
		imageDescriptions := []string{}
		otherFiles := []string{}

		for _, content := range fileContents {
			if strings.Contains(content, "Описание изображения") {
				imageDescriptions = append(imageDescriptions, content)
			} else {
				otherFiles = append(otherFiles, content)
			}
		}

		prompt.WriteString("Данные (используй только если относятся к вопросу):\n")

		if len(imageDescriptions) > 0 {
			for _, content := range imageDescriptions {
				if idx := strings.Index(content, "Описание изображения"); idx != -1 {
					descStart := strings.Index(content[idx:], ":")
					if descStart != -1 {
						description := strings.TrimSpace(content[idx+descStart+1:])
						// Логируем, что именно отправляем основной модели
						logDesc := description
						if len(logDesc) > 800 {
							logDesc = logDesc[:800] + "... [обрезано для лога]"
						}
						fmt.Printf("DEBUG_IMG: [ЧАТ] Описание изображения, передаваемое основной модели: %s\n", logDesc)
						prompt.WriteString("- Фото: " + description + "\n")
					}
				}
			}
		}

		for _, content := range otherFiles {
			if len(content) > 1200 {
				content = content[:1200] + "... [обрезано]"
			}
			prompt.WriteString("- Документ: " + content + "\n")
		}

		prompt.WriteString("Не упоминай наличие или количество файлов, если пользователь не спрашивал.\n\n")
	} else {
		prompt.WriteString("ДАННЫХ: Нет загруженных файлов. Отвечай на основе вопроса и бизнес-логики.\n\n")
	}

	// ВОПРОС ПОЛЬЗОВАТЕЛЯ
	prompt.WriteString("ВОПРОС: " + message + "\n\n")

	// КАТЕГОРИЯ (ЕСЛИ ЕСТЬ)
	if category != "" {
		categoryNames := map[string]string{
			"financial": "Финансы",
			"legal":     "Юридические вопросы",
			"hr":        "Персонал",
			"marketing": "Маркетинг",
		}
		if name, ok := categoryNames[category]; ok {
			prompt.WriteString("ТЕМА: " + name + "\n\n")
		}
	}

	// Краткие правила ответа
	prompt.WriteString("Правила ответа:\n")
	prompt.WriteString("- Начни сразу с ответа на вопрос.\n")
	prompt.WriteString("- Пиши на русском, ясно и по делу.\n")
	prompt.WriteString("- При необходимости задай до двух уточняющих вопросов в конце.\n")
	prompt.WriteString("- Используй данные из файлов тихо, только если они относятся к вопросу.\n\n")

	prompt.WriteString("Дай ответ сейчас:\n")

	return prompt.String()
}

func callOllamaAPI(prompt string, urls []string, modelName string, history []models.Message, imagePaths []string, hasImages bool, isFirstMessage bool) (string, error) {
	fmt.Printf("DEBUG: Вызываю Ollama API, URLS: %s, модель: %s, длина промпта: %d, история: %d сообщений, первое сообщение: %v\n",
		strings.Join(urls, " | "), modelName, len(prompt), len(history), isFirstMessage)

	// Формируем массив сообщений с историей
	messages := make([]map[string]interface{}, 0)

	// Добавляем историю разговора с временными метками
	for _, msg := range history {
		if msg.Message != "" {
			// Форматируем время для лучшего понимания контекста
			timeStr := msg.CreatedAt.Format("2006-01-02 15:04:05")
			content := fmt.Sprintf("[%s] %s", timeStr, msg.Message)
			messages = append(messages, map[string]interface{}{
				"role":    "user",
				"content": content,
			})
		}
		if msg.Response != "" {
			// Форматируем время для ответа ассистента
			timeStr := msg.CreatedAt.Format("2006-01-02 15:04:05")
			content := fmt.Sprintf("[%s] %s", timeStr, msg.Response)
			messages = append(messages, map[string]interface{}{
				"role":    "assistant",
				"content": content,
			})
		}
	}

	// Добавляем текущий промпт (описания изображений уже включены в промпт)
	messages = append(messages, map[string]interface{}{
		"role":    "user",
		"content": prompt,
	})

	// Формат запроса для Ollama API
	payload := map[string]interface{}{
		"model":    modelName,
		"messages": messages,
		"stream":   false,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("ошибка маршалинга запроса: %v", err)
	}

	var lastErr error
	for _, url := range urls {
		req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
		if err != nil {
			lastErr = err
			continue
		}

		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{
			Timeout: getOllamaTimeout(), // Увеличиваем таймаут для локальной модели
		}

		fmt.Printf("DEBUG: Отправляю запрос к Ollama API... URL: %s\n", url)
		resp, err := client.Do(req)
		if err != nil {
			fmt.Printf("ERROR: Ошибка выполнения запроса к Ollama (%s): %v\n", url, err)
			lastErr = err
			continue
		}
		defer resp.Body.Close()

		fmt.Printf("DEBUG: Статус ответа: %d\n", resp.StatusCode)

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Printf("ERROR: Ошибка чтения ответа Ollama (%s): %v\n", url, err)
			lastErr = err
			continue
		}

		fmt.Printf("DEBUG: Размер ответа: %d байт\n", len(body))
		if len(body) > 0 && len(body) < 500 {
			fmt.Printf("DEBUG: Полный ответ API: %s\n", string(body))
		}

		// Проверяем статус код
		if resp.StatusCode != 200 {
			errorMsg := string(body)
			if len(errorMsg) > 200 {
				errorMsg = errorMsg[:200]
			}
			fmt.Printf("ERROR: API вернул ошибку: %d, тело: %s\n", resp.StatusCode, errorMsg)
			lastErr = fmt.Errorf("API вернул статус %d: %s", resp.StatusCode, errorMsg)
			continue
		}

		// Парсим ответ Ollama
		var ollamaResponse map[string]interface{}
		if err := json.Unmarshal(body, &ollamaResponse); err != nil {
			fmt.Printf("ERROR: Ошибка парсинга ответа Ollama (%s): %v\n", url, err)
			lastErr = err
			continue
		}

		fmt.Printf("DEBUG: Ответ Ollama: %+v\n", ollamaResponse)

		// Извлекаем сообщение из ответа
		if messageObj, ok := ollamaResponse["message"].(map[string]interface{}); ok {
			if content, ok := messageObj["content"].(string); ok {
				fmt.Printf("DEBUG: Найден content, длина: %d\n", len(content))
				cleaned := cleanGeneratedText(content)
				fmt.Printf("DEBUG: Очищенный текст, длина: %d\n", len(cleaned))
				return cleaned, nil
			}
		}

		// Альтернативный формат (если ответ приходит в другом виде)
		if content, ok := ollamaResponse["content"].(string); ok {
			fmt.Printf("DEBUG: Найден content напрямую, длина: %d\n", len(content))
			cleaned := cleanGeneratedText(content)
			return cleaned, nil
		}

		fmt.Printf("ERROR: Не удалось найти content в ответе. Структура: %s\n", string(body))
		lastErr = fmt.Errorf("не удалось найти content в ответе API (%s)", url)
	}

	if lastErr != nil {
		return "", lastErr
	}

	return "", fmt.Errorf("пустой ответ от Ollama API")
}

func cleanGeneratedText(text string) string {
	// Убираем лишние части промпта из ответа
	text = strings.TrimSpace(text)

	// Убираем теги инструкций если есть
	text = strings.ReplaceAll(text, "[INST]", "")
	text = strings.ReplaceAll(text, "[/INST]", "")
	text = strings.ReplaceAll(text, "<s>", "")
	text = strings.ReplaceAll(text, "</s>", "")

	// Убираем повторяющийся промпт в начале (модель иногда возвращает промпт + ответ)
	// Ищем где заканчивается промпт и начинается ответ
	if strings.Contains(text, "НАЧНИ СВОЙ АНАЛИЗ И ОТВЕТ:") {
		parts := strings.Split(text, "НАЧНИ СВОЙ АНАЛИЗ И ОТВЕТ:")
		if len(parts) > 1 {
			text = strings.TrimSpace(parts[1])
		}
	}

	// Убираем повторяющиеся части промпта
	if strings.Contains(text, "ВОПРОС ВЛАДЕЛЬЦА БИЗНЕСА:") {
		// Берем только часть после вопроса
		idx := strings.Index(text, "ВОПРОС ВЛАДЕЛЬЦА БИЗНЕСА:")
		if idx > 0 {
			// Ищем где начинается ответ (обычно после инструкций)
			afterQuestion := text[idx:]
			if strings.Contains(afterQuestion, "ИНСТРУКЦИИ ДЛЯ ОТВЕТА:") {
				parts := strings.Split(afterQuestion, "ИНСТРУКЦИИ ДЛЯ ОТВЕТА:")
				if len(parts) > 1 {
					// Берем часть после инструкций
					afterInstructions := strings.Split(parts[1], "НАЧНИ СВОЙ АНАЛИЗ И ОТВЕТ:")
					if len(afterInstructions) > 1 {
						text = strings.TrimSpace(afterInstructions[1])
					} else {
						text = strings.TrimSpace(parts[1])
					}
				}
			}
		}
	}

	return strings.TrimSpace(text)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func generateSimpleResponse(message, category, specialization string, fileContents []string) string {
	var response strings.Builder
	messageLower := strings.ToLower(message)
	mentionFiles := questionMentionsFiles(message)

	// Анализ файлов для поиска информации
	allFileText := strings.Join(fileContents, "\n\n")
	allFileTextLower := strings.ToLower(allFileText)

	fmt.Printf("DEBUG: message='%s', category='%s', files=%d, textLength=%d\n", message, category, len(fileContents), len(allFileText))

	// Финансовые вопросы
	if category == "financial" || strings.Contains(messageLower, "прибыль") || strings.Contains(messageLower, "выручка") || strings.Contains(messageLower, "доход") || strings.Contains(messageLower, "расход") {
		response.WriteString("📊 **Финансовый анализ:**\n\n")

		if len(fileContents) > 0 {
			// Поиск данных о прибыли
			if strings.Contains(allFileTextLower, "прибыль") {
				profitLines := extractLinesContaining(allFileText, []string{"прибыль", "чистая прибыль"})
				if len(profitLines) > 0 {
					response.WriteString("**Анализ прибыли:**\n")
					for _, line := range profitLines {
						if len(line) > 0 && len(line) < 200 {
							response.WriteString(fmt.Sprintf("- %s\n", strings.TrimSpace(line)))
						}
					}
					response.WriteString("\n")
				}
			}

			// Поиск данных о выручке
			if strings.Contains(allFileTextLower, "выручка") {
				revenueLines := extractLinesContaining(allFileText, []string{"выручка", "общая выручка"})
				if len(revenueLines) > 0 {
					response.WriteString("**Анализ выручки:**\n")
					for _, line := range revenueLines {
						if len(line) > 0 && len(line) < 200 {
							response.WriteString(fmt.Sprintf("- %s\n", strings.TrimSpace(line)))
						}
					}
					response.WriteString("\n")
				}
			}

			// Поиск данных о росте
			if strings.Contains(allFileTextLower, "рост") {
				growthLines := extractLinesContaining(allFileText, []string{"рост", "увеличил"})
				if len(growthLines) > 0 {
					response.WriteString("**Динамика роста:**\n")
					for i, line := range growthLines {
						if i < 3 && len(line) > 0 && len(line) < 200 {
							response.WriteString(fmt.Sprintf("- %s\n", strings.TrimSpace(line)))
						}
					}
					response.WriteString("\n")
				}
			}

			// Если ничего не найдено, даем общий ответ
			if !strings.Contains(allFileTextLower, "прибыль") && !strings.Contains(allFileTextLower, "выручка") {
				if mentionFiles {
					response.WriteString("В доступных данных почти нет детальной финансовой информации.\n")
				}
				response.WriteString("Опираюсь на ваш вопрос и могу дать общий ориентир по управлению прибылью и выручкой, без точных цифр.\n\n")
			}
		} else {
			// Нет файлов — всё равно даём полезный общий ответ, без навязчивых просьб
			response.WriteString("Сейчас опираюсь только на ваш вопрос.\n")
			response.WriteString("Ниже дам общий, но практический разбор ситуации и идеи, что можно сделать.\n\n")
		}
	}

	// Вопросы по персоналу
	if category == "hr" || strings.Contains(messageLower, "сотрудник") || strings.Contains(messageLower, "работник") || strings.Contains(messageLower, "персонал") {
		response.WriteString("👥 **Информация о персонале:**\n\n")

		if len(fileContents) > 0 {
			if strings.Contains(allFileTextLower, "сотрудник") || strings.Contains(allFileTextLower, "работник") {
				// Поиск информации о сотрудниках
				employeeInfo := extractEmployeeInfo(allFileText)
				if len(employeeInfo) > 0 {
					response.WriteString(employeeInfo)
				} else {
					if mentionFiles {
						response.WriteString("В данных есть информация о сотрудниках, но требуется более детальный анализ.\n\n")
					}
				}
			} else {
				if mentionFiles {
					response.WriteString("В доступных данных почти нет явных данных о сотрудниках, поэтому дальше общий совет по работе с командой.\n\n")
				} else {
					response.WriteString("Данных о сотрудниках почти нет, поэтому дальше общий совет по работе с командой.\n\n")
				}
			}
		} else {
			response.WriteString("Опираюсь только на ваш вопрос и общий опыт.\n\n")
		}
	}

	// Юридические вопросы
	if category == "legal" {
		response.WriteString("⚖️ **Юридический вопрос:**\n\n")
		response.WriteString("Для точных ответов на юридические вопросы рекомендую проконсультироваться с юристом.\n")
		response.WriteString("Я могу помочь с общими вопросами, но не могу давать юридические консультации.\n\n")
	}

	// Общие вопросы или если категория не определена
	if category == "" || category == "marketing" {
		// Проверяем наличие файлов
		if len(fileContents) > 0 {
			// Анализируем вопрос пользователя
			hasFinancialQuestion := strings.Contains(messageLower, "прибыль") ||
				strings.Contains(messageLower, "выручка") ||
				strings.Contains(messageLower, "доход") ||
				strings.Contains(messageLower, "расход") ||
				strings.Contains(messageLower, "продаж")

			hasEmployeeQuestion := strings.Contains(messageLower, "сотрудник") ||
				strings.Contains(messageLower, "работник") ||
				strings.Contains(messageLower, "персонал")

			hasGrowthQuestion := strings.Contains(messageLower, "как") &&
				(strings.Contains(messageLower, "вырос") || strings.Contains(messageLower, "рост"))

			// Если есть конкретный вопрос, пытаемся найти ответ
			if hasFinancialQuestion {
				financialInfo := extractFinancialInfo(allFileText, messageLower)
				if financialInfo != "" {
					response.WriteString(financialInfo)
				} else {
					response.WriteString("📊 **Финансовый анализ:**\n\n")
					response.WriteString("Не нашел точной информации по вашему вопросу.\n")
					response.WriteString("Попробуйте задать вопрос более конкретно, например:\n")
					response.WriteString("- Какая прибыль в ноябре?\n")
					response.WriteString("- Сколько выручки в декабре?\n\n")
				}
			} else if hasEmployeeQuestion {
				employeeInfo := extractEmployeeInfo(allFileText)
				if employeeInfo != "" {
					response.WriteString(employeeInfo)
				} else {
					response.WriteString("👥 **Информация о персонале:**\n\n")
					if mentionFiles {
						response.WriteString("Есть данные о сотрудниках.\n")
					}
					response.WriteString("Задайте конкретный вопрос, например:\n")
					response.WriteString("- Сколько у меня сотрудников?\n")
					response.WriteString("- Какая зарплата у бариста?\n\n")
				}
			} else if hasGrowthQuestion {
				growthInfo := extractGrowthInfo(allFileText)
				if growthInfo != "" {
					response.WriteString(growthInfo)
				} else {
					// Пытаемся найти данные о росте вручную
					if strings.Contains(allFileTextLower, "ноябрь") && strings.Contains(allFileTextLower, "декабрь") {
						response.WriteString("📈 **Анализ роста:**\n\n")
						response.WriteString("Найдены данные за ноябрь и декабрь. Сравниваю показатели...\n\n")

						// Ищем прибыль
						if strings.Contains(allFileTextLower, "прибыль") {
							profitLines := extractLinesContaining(allFileText, []string{"прибыль", "чистая прибыль"})
							for i, line := range profitLines {
								if i < 3 && len(line) < 150 {
									response.WriteString(fmt.Sprintf("- %s\n", strings.TrimSpace(line)))
								}
							}
							response.WriteString("\n")
						}

						// Ищем выручку
						if strings.Contains(allFileTextLower, "выручка") {
							revenueLines := extractLinesContaining(allFileText, []string{"выручка", "общая выручка"})
							for i, line := range revenueLines {
								if i < 3 && len(line) < 150 {
									response.WriteString(fmt.Sprintf("- %s\n", strings.TrimSpace(line)))
								}
							}
							response.WriteString("\n")
						}
					} else {
						response.WriteString("Для точного ответа о росте нужны данные за разные периоды.\n\n")
					}
				}
			} else {
				// Общий ответ, если файлы есть, но вопрос не специфичный
				response.WriteString("Могу помочь с анализом данных о вашем бизнесе.\n\n")

				// Показываем что найдено
				if strings.Contains(allFileTextLower, "прибыль") || strings.Contains(allFileTextLower, "выручка") {
					if mentionFiles {
						response.WriteString("✅ Нашлись финансовые данные\n")
					}
				}
				if strings.Contains(allFileTextLower, "сотрудник") || strings.Contains(allFileTextLower, "работник") {
					if mentionFiles {
						response.WriteString("✅ Есть информация о персонале\n")
					}
				}
				if strings.Contains(allFileTextLower, "ноябрь") || strings.Contains(allFileTextLower, "декабрь") {
					if mentionFiles {
						response.WriteString("✅ Есть данные за разные периоды\n")
					}
				}

				response.WriteString("\n**Задайте конкретный вопрос, например:**\n")
				response.WriteString("- Как выросла прибыль?\n")
				response.WriteString("- Сколько у меня сотрудников?\n")
				response.WriteString("- Какая выручка в декабре?\n\n")
			}
		} else {
			// Нет файлов — отвечаем по сообщению, без давления на пользователя
			response.WriteString("Опираюсь на ваше сообщение.\n")
			response.WriteString("Дам общий разбор ситуации и идеи, что можно сделать дальше.\n\n")
		}
	}

	if specialization != "" {
		response.WriteString(fmt.Sprintf("**Ваш бизнес:** %s\n", specialization))
	}

	return response.String()
}

// Вспомогательные функции для извлечения информации

// questionMentionsFiles определяет, просит ли пользователь явно говорить о файлах
func questionMentionsFiles(message string) bool {
	msg := strings.ToLower(message)
	keywords := []string{
		"файл", "файлы", "документ", "документы", "прикреп", "приложен", "вложен",
		"pdf", "doc", "docx", "xls", "xlsx", "csv", "ppt", "pptx",
		"скрин", "скриншот", "изображение", "картинка", "отчет", "отчёт", "таблиц",
	}
	for _, kw := range keywords {
		if strings.Contains(msg, kw) {
			return true
		}
	}
	return false
}

func extractLinesContaining(text string, keywords []string) []string {
	lines := strings.Split(text, "\n")
	var result []string
	for _, line := range lines {
		lineLower := strings.ToLower(line)
		for _, keyword := range keywords {
			if strings.Contains(lineLower, strings.ToLower(keyword)) {
				result = append(result, line)
				break
			}
		}
	}
	return result
}

func extractEmployeeInfo(text string) string {
	var result strings.Builder
	lines := strings.Split(text, "\n")

	employeeCount := 0
	var employees []string

	for i, line := range lines {
		lineLower := strings.ToLower(line)
		if strings.Contains(lineLower, "сотрудник") || strings.Contains(lineLower, "работник") {
			employeeCount++
			// Берем следующие несколько строк как информацию о сотруднике
			employeeInfo := ""
			for j := i; j < len(lines) && j < i+5; j++ {
				if strings.TrimSpace(lines[j]) != "" {
					employeeInfo += lines[j] + "\n"
				}
			}
			if len(employeeInfo) < 300 {
				employees = append(employees, employeeInfo)
			}
			if len(employees) >= 3 {
				break
			}
		}
	}

	if employeeCount > 0 {
		result.WriteString("**Найдено информации о сотрудниках:**\n")
		result.WriteString("- Всего сотрудников: найдено упоминаний\n")
		for i, emp := range employees {
			if i < 2 {
				result.WriteString(fmt.Sprintf("\n**Сотрудник %d:**\n%s", i+1, emp))
			}
		}
		result.WriteString("\n")
	}

	return result.String()
}

func extractGrowthInfo(text string) string {
	var result strings.Builder
	textLower := strings.ToLower(text)

	// Поиск информации о росте
	if strings.Contains(textLower, "рост") {
		growthLines := extractLinesContaining(text, []string{"рост", "вырос", "увеличил", "сравнение"})
		if len(growthLines) > 0 {
			result.WriteString("📈 **Анализ роста:**\n\n")
			for i, line := range growthLines {
				if i < 5 && len(line) > 0 && len(line) < 200 {
					result.WriteString(fmt.Sprintf("- %s\n", strings.TrimSpace(line)))
				}
			}
			result.WriteString("\n")
		}
	}

	// Поиск сравнения периодов
	if strings.Contains(textLower, "ноябрь") && strings.Contains(textLower, "декабрь") {
		result.WriteString("📊 **Сравнение периодов:**\n\n")

		// Ищем конкретные числа
		lines := strings.Split(text, "\n")
		var novemberProfit, decemberProfit string
		var novemberRevenue, decemberRevenue string

		for i, line := range lines {
			lineLower := strings.ToLower(line)
			if strings.Contains(lineLower, "ноябрь") {
				// Ищем прибыль в ноябре
				if strings.Contains(lineLower, "прибыль") {
					for j := i; j < len(lines) && j < i+3; j++ {
						if strings.Contains(strings.ToLower(lines[j]), "прибыль") {
							novemberProfit = strings.TrimSpace(lines[j])
							break
						}
					}
				}
				// Ищем выручку в ноябре
				if strings.Contains(lineLower, "выручка") {
					for j := i; j < len(lines) && j < i+3; j++ {
						if strings.Contains(strings.ToLower(lines[j]), "выручка") {
							novemberRevenue = strings.TrimSpace(lines[j])
							break
						}
					}
				}
			}
			if strings.Contains(lineLower, "декабрь") {
				// Ищем прибыль в декабре
				if strings.Contains(lineLower, "прибыль") {
					for j := i; j < len(lines) && j < i+3; j++ {
						if strings.Contains(strings.ToLower(lines[j]), "прибыль") {
							decemberProfit = strings.TrimSpace(lines[j])
							break
						}
					}
				}
				// Ищем выручку в декабре
				if strings.Contains(lineLower, "выручка") {
					for j := i; j < len(lines) && j < i+3; j++ {
						if strings.Contains(strings.ToLower(lines[j]), "выручка") {
							decemberRevenue = strings.TrimSpace(lines[j])
							break
						}
					}
				}
			}
		}

		if novemberProfit != "" || decemberProfit != "" {
			result.WriteString("**Прибыль:**\n")
			if novemberProfit != "" {
				result.WriteString(fmt.Sprintf("Ноябрь: %s\n", novemberProfit))
			}
			if decemberProfit != "" {
				result.WriteString(fmt.Sprintf("Декабрь: %s\n", decemberProfit))
			}
			result.WriteString("\n")
		}

		if novemberRevenue != "" || decemberRevenue != "" {
			result.WriteString("**Выручка:**\n")
			if novemberRevenue != "" {
				result.WriteString(fmt.Sprintf("Ноябрь: %s\n", novemberRevenue))
			}
			if decemberRevenue != "" {
				result.WriteString(fmt.Sprintf("Декабрь: %s\n", decemberRevenue))
			}
			result.WriteString("\n")
		}

		// Ищем строки с ростом
		growthLines := extractLinesContaining(text, []string{"рост", "вырос", "увеличил", "+"})
		if len(growthLines) > 0 {
			result.WriteString("**Динамика:**\n")
			for i, line := range growthLines {
				if i < 3 && len(line) < 150 {
					result.WriteString(fmt.Sprintf("- %s\n", strings.TrimSpace(line)))
				}
			}
			result.WriteString("\n")
		}
	}

	if result.Len() == 0 {
		return ""
	}

	return result.String()
}

func extractFinancialInfo(text string, messageLower string) string {
	var result strings.Builder

	result.WriteString("📊 **Финансовый анализ:**\n\n")

	// Ищем прибыль
	if strings.Contains(messageLower, "прибыль") {
		profitLines := extractLinesContaining(text, []string{"прибыль", "чистая прибыль"})
		if len(profitLines) > 0 {
			result.WriteString("**Прибыль:**\n")
			for i, line := range profitLines {
				if i < 5 && len(line) > 0 && len(line) < 200 {
					result.WriteString(fmt.Sprintf("- %s\n", strings.TrimSpace(line)))
				}
			}
			result.WriteString("\n")
		}
	}

	// Ищем выручку
	if strings.Contains(messageLower, "выручка") || strings.Contains(messageLower, "доход") {
		revenueLines := extractLinesContaining(text, []string{"выручка", "общая выручка", "доход"})
		if len(revenueLines) > 0 {
			result.WriteString("**Выручка:**\n")
			for i, line := range revenueLines {
				if i < 5 && len(line) > 0 && len(line) < 200 {
					result.WriteString(fmt.Sprintf("- %s\n", strings.TrimSpace(line)))
				}
			}
			result.WriteString("\n")
		}
	}

	// Ищем расходы
	if strings.Contains(messageLower, "расход") {
		expenseLines := extractLinesContaining(text, []string{"расход", "затрат"})
		if len(expenseLines) > 0 {
			result.WriteString("**Расходы:**\n")
			for i, line := range expenseLines {
				if i < 5 && len(line) > 0 && len(line) < 200 {
					result.WriteString(fmt.Sprintf("- %s\n", strings.TrimSpace(line)))
				}
			}
			result.WriteString("\n")
		}
	}

	if result.Len() < 50 {
		return ""
	}

	return result.String()
}

// readFileContent устаревшая функция, используйте ReadFileContent из file_processor.go
// Оставлена для обратной совместимости
func readFileContent(filePath string) (string, error) {
	return ReadFileContent(filePath, "", "")
}

// getOllamaURLs возвращает список URL для Ollama: из OLLAMA_URL (или OLLAMA_URLS через запятую) + localhost
func getOllamaURLs() []string {
	urlSet := make(map[string]struct{})

	// Основной URL
	if env := os.Getenv("OLLAMA_URL"); strings.TrimSpace(env) != "" {
		urlSet[strings.TrimSpace(env)] = struct{}{}
	}

	// Дополнительные URL через OLLAMA_URLS (через запятую)
	if env := os.Getenv("OLLAMA_URLS"); strings.TrimSpace(env) != "" {
		parts := strings.Split(env, ",")
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				urlSet[p] = struct{}{}
			}
		}
	}

	// Локальный fallback
	urlSet["http://localhost:11434/api/chat"] = struct{}{}

	// Вытаскиваем в слайс
	urls := make([]string, 0, len(urlSet))
	for u := range urlSet {
		urls = append(urls, u)
	}

	return urls
}

// getOllamaTimeout возвращает таймаут HTTP-клиента для Ollama.
// Можно задать через переменную окружения OLLAMA_HTTP_TIMEOUT_SECONDS.
// По умолчанию 300 секунд, чтобы дождаться прогрева больших моделей.
func getOllamaTimeout() time.Duration {
	const defaultSeconds = 300
	if env := os.Getenv("OLLAMA_HTTP_TIMEOUT_SECONDS"); env != "" {
		if v, err := strconv.Atoi(env); err == nil && v > 0 {
			return time.Duration(v) * time.Second
		}
	}
	return defaultSeconds * time.Second
}
