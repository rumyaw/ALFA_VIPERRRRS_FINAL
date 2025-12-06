package ai

import (
	"archive/zip"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
)

// ReadFileContent читает содержимое файла в зависимости от его типа.
// displayName используется для дружелюбного отображения (оригинальное имя файла),
// если доступно; при отсутствии берется имя из filePath.
func ReadFileContent(filePath, fileType, displayName string) (string, error) {
	ext := strings.ToLower(fileType)
	name := displayName
	if strings.TrimSpace(name) == "" {
		name = filepath.Base(filePath)
	}
	
	switch ext {
	case "txt", "text":
		return readTextFile(filePath)
	case "csv":
		return readCSVFile(filePath)
	case "pdf":
		return readPDFFile(filePath)
	case "docx":
		return readDOCXFile(filePath)
	case "xlsx", "xls":
		return readXLSXFile(filePath)
	case "pptx", "ppt":
		return readPPTXFile(filePath)
	case "jpg", "jpeg", "png", "gif", "bmp":
		// Изображения уже обрабатываются отдельно, возвращаем информацию о файле
		return fmt.Sprintf("[Изображение: %s. Для анализа изображений используется OCR или описание содержимого.]", name), nil
	default:
		// Пробуем прочитать как текстовый файл
		return readTextFile(filePath)
	}
}

// readTextFile читает обычный текстовый файл
func readTextFile(filePath string) (string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("ошибка чтения текстового файла: %v", err)
	}

	// Ограничиваем размер для API (50KB текста)
	maxSize := 50000
	if len(content) > maxSize {
		return string(content[:maxSize]) + "\n\n[... файл обрезан из-за размера ...]", nil
	}

	return string(content), nil
}

// readCSVFile читает CSV файл и преобразует в текст
func readCSVFile(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("ошибка открытия CSV файла: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = ','
	reader.LazyQuotes = true

	records, err := reader.ReadAll()
	if err != nil {
		return "", fmt.Errorf("ошибка парсинга CSV: %v", err)
	}

	var result strings.Builder
	result.WriteString("[CSV файл]\n")
	
	maxRows := 1000 // Ограничиваем количество строк
	for i, record := range records {
		if i >= maxRows {
			result.WriteString(fmt.Sprintf("\n[... всего строк: %d, показано: %d ...]", len(records), maxRows))
			break
		}
		result.WriteString(strings.Join(record, " | "))
		result.WriteString("\n")
	}

	content := result.String()
	maxSize := 50000
	if len(content) > maxSize {
		return content[:maxSize] + "\n\n[... файл обрезан из-за размера ...]", nil
	}

	return content, nil
}

// readPDFFile читает PDF файл и извлекает текст
// ВНИМАНИЕ: Для работы с PDF требуется установка библиотеки MuPDF (libmupdf.dll)
// На данный момент обработка PDF отключена из-за отсутствия системных зависимостей
func readPDFFile(filePath string) (string, error) {
	// Библиотека go-fitz требует libmupdf.dll, которая не установлена
	// Возвращаем информативное сообщение вместо паники
	return "", fmt.Errorf("обработка PDF файлов временно недоступна: требуется установка библиотеки MuPDF (libmupdf.dll). Пожалуйста, используйте другие форматы файлов (TXT, DOCX, XLSX, CSV) или установите MuPDF для поддержки PDF")
}

// readDOCXFile читает DOCX файл и извлекает текст
func readDOCXFile(filePath string) (string, error) {
	// DOCX - это ZIP архив с XML файлами
	r, err := zip.OpenReader(filePath)
	if err != nil {
		return "", fmt.Errorf("ошибка открытия DOCX: %v", err)
	}
	defer r.Close()

	// Ищем основной файл документа
	var docFile *zip.File
	for _, f := range r.File {
		if f.Name == "word/document.xml" {
			docFile = f
			break
		}
	}

	if docFile == nil {
		return "", fmt.Errorf("не найден файл word/document.xml в DOCX")
	}

	// Открываем и читаем XML
	rc, err := docFile.Open()
	if err != nil {
		return "", fmt.Errorf("ошибка чтения document.xml: %v", err)
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		return "", fmt.Errorf("ошибка чтения данных: %v", err)
	}

	// Парсим XML и извлекаем текст
	type TextElement struct {
		Text string `xml:",chardata"`
	}
	type Run struct {
		Text TextElement `xml:"t"`
	}
	type Paragraph struct {
		Runs []Run `xml:"r"`
	}
	type Body struct {
		Paragraphs []Paragraph `xml:"p"`
	}
	type Document struct {
		XMLName xml.Name `xml:"document"`
		Body    Body     `xml:"body"`
	}

	var doc Document
	if err := xml.Unmarshal(data, &doc); err != nil {
		// Если парсинг не удался, используем простой метод извлечения текста
		return extractTextFromXML(string(data)), nil
	}

	// Извлекаем текст из структурированного XML
	var result strings.Builder
	result.WriteString("[DOCX файл]\n\n")
	
	for _, para := range doc.Body.Paragraphs {
		for _, run := range para.Runs {
			if run.Text.Text != "" {
				result.WriteString(run.Text.Text)
			}
		}
		result.WriteString("\n")
	}

	content := result.String()
	maxSize := 50000
	if len(content) > maxSize {
		return content[:maxSize] + "\n\n[... файл обрезан из-за размера ...]", nil
	}

	return content, nil
}

// extractTextFromXML извлекает текст из XML используя простой метод поиска тегов <w:t>
func extractTextFromXML(xmlContent string) string {
	var result strings.Builder
	result.WriteString("[DOCX файл]\n\n")
	
	// Ищем все теги <w:t> и извлекаем текст между ними
	startTag := "<w:t"
	endTag := "</w:t>"
	
	pos := 0
	for {
		startIdx := strings.Index(xmlContent[pos:], startTag)
		if startIdx == -1 {
			break
		}
		startIdx += pos
		
		// Находим начало текста (после >)
		textStart := strings.Index(xmlContent[startIdx:], ">")
		if textStart == -1 {
			break
		}
		textStart += startIdx + 1
		
		// Находим конец текста
		endIdx := strings.Index(xmlContent[textStart:], endTag)
		if endIdx == -1 {
			break
		}
		endIdx += textStart
		
		text := xmlContent[textStart:endIdx]
		// Декодируем XML entities
		text = strings.ReplaceAll(text, "&lt;", "<")
		text = strings.ReplaceAll(text, "&gt;", ">")
		text = strings.ReplaceAll(text, "&amp;", "&")
		text = strings.ReplaceAll(text, "&quot;", "\"")
		text = strings.ReplaceAll(text, "&apos;", "'")
		
		if strings.TrimSpace(text) != "" {
			result.WriteString(strings.TrimSpace(text))
			result.WriteString(" ")
		}
		
		pos = endIdx + len(endTag)
	}
	
	return result.String()
}

// readXLSXFile читает XLSX файл и преобразует в текст
func readXLSXFile(filePath string) (string, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return "", fmt.Errorf("ошибка открытия XLSX: %v", err)
	}
	defer f.Close()

	var result strings.Builder
	result.WriteString("[XLSX файл]\n\n")

	// Получаем список всех листов
	sheetList := f.GetSheetList()
	
	maxSheets := 10
	sheetsToRead := len(sheetList)
	if sheetsToRead > maxSheets {
		sheetsToRead = maxSheets
	}

	for i, sheetName := range sheetList {
		if i >= maxSheets {
			result.WriteString(fmt.Sprintf("\n[... всего листов: %d, показано: %d ...]", len(sheetList), maxSheets))
			break
		}

		result.WriteString(fmt.Sprintf("=== Лист: %s ===\n", sheetName))

		// Получаем все строки листа
		rows, err := f.GetRows(sheetName)
		if err != nil {
			continue
		}

		maxRows := 500
		for j, row := range rows {
			if j >= maxRows {
				result.WriteString(fmt.Sprintf("\n[... всего строк: %d, показано: %d ...]", len(rows), maxRows))
				break
			}
			
			// Объединяем ячейки строки через разделитель
			cells := make([]string, 0, len(row))
			for _, cell := range row {
				if cell != "" {
					cells = append(cells, cell)
				}
			}
			if len(cells) > 0 {
				result.WriteString(strings.Join(cells, " | "))
				result.WriteString("\n")
			}
		}
		result.WriteString("\n")
	}

	content := result.String()
	maxSize := 50000
	if len(content) > maxSize {
		return content[:maxSize] + "\n\n[... файл обрезан из-за размера ...]", nil
	}

	return content, nil
}

// readPPTXFile читает PPTX файл и извлекает текст из XML
func readPPTXFile(filePath string) (string, error) {
	// PPTX - это ZIP архив с XML файлами
	r, err := zip.OpenReader(filePath)
	if err != nil {
		return "", fmt.Errorf("ошибка открытия PPTX: %v", err)
	}
	defer r.Close()

	var result strings.Builder
	result.WriteString("[PPTX файл]\n\n")

	// Структура для парсинга XML слайдов
	type TextElement struct {
		Text string `xml:"t"`
	}
	type Paragraph struct {
		Runs []struct {
			Text TextElement `xml:"t"`
		} `xml:"r"`
	}
	type TextBody struct {
		Paragraphs []Paragraph `xml:"p"`
	}

	slideCount := 0
	maxSlides := 50

	// Ищем файлы слайдов (ppt/slides/slide*.xml)
	for _, f := range r.File {
		if slideCount >= maxSlides {
			break
		}

		if strings.HasPrefix(f.Name, "ppt/slides/slide") && strings.HasSuffix(f.Name, ".xml") {
			slideCount++
			result.WriteString(fmt.Sprintf("--- Слайд %d ---\n", slideCount))

			rc, err := f.Open()
			if err != nil {
				continue
			}

			data, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				continue
			}

			// Простой парсинг текста из XML (ищем теги <a:t>)
			xmlContent := string(data)
			// Извлекаем текст между тегами <a:t> и </a:t>
			startTag := "<a:t"
			endTag := "</a:t>"
			
			pos := 0
			for {
				startIdx := strings.Index(xmlContent[pos:], startTag)
				if startIdx == -1 {
					break
				}
				startIdx += pos
				
				// Находим начало текста (после >)
				textStart := strings.Index(xmlContent[startIdx:], ">")
				if textStart == -1 {
					break
				}
				textStart += startIdx + 1
				
				// Находим конец текста
				endIdx := strings.Index(xmlContent[textStart:], endTag)
				if endIdx == -1 {
					break
				}
				endIdx += textStart
				
				text := xmlContent[textStart:endIdx]
				if strings.TrimSpace(text) != "" {
					result.WriteString(strings.TrimSpace(text))
					result.WriteString(" ")
				}
				
				pos = endIdx + len(endTag)
			}
			result.WriteString("\n\n")
		}
	}

	if slideCount == 0 {
		return "", fmt.Errorf("не удалось извлечь слайды из PPTX файла")
	}

	content := result.String()
	maxSize := 50000
	if len(content) > maxSize {
		return content[:maxSize] + "\n\n[... файл обрезан из-за размера ...]", nil
	}

	return content, nil
}
