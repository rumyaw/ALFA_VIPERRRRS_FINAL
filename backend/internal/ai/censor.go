package ai

import "strings"

// Список нецензурных слов (расширенный набор для демонстрации)
var profanityWords = []string{
	// Основные матерные слова
	"хуй", "хуйня", "хуе", "хуя", "хуи", "хуё", "хуево", "хуев", "хуевый", "хуйло", "хуйню",
	"бля", "блядь", "блять", "бляд", "блядский", "блядская", "блядское", "блядина", "блядки",
	"ебан", "ебать", "ебал", "ебала", "ебало", "ебану", "ебанный", "ебанная", "ебаный", "ебаная",
	"пизд", "пизда", "пиздец", "пиздатый", "пиздатая", "пиздатое", "пиздить", "пиздишь",
	"нахуй", "нахуя", "похуй", "похуя", "охуе", "охуел", "охуела", "охуеть", "охуенный",
	"сука", "суки", "сукин", "сучара", "сучий",
	"мудак", "мудаки", "мудацкий", "мудачок",
	"гандон", "гондон",
	"заеб", "заеба", "заебись", "заебать", "заебали",
	"уеб", "уеба", "уебан", "уебище",
	"долбоеб", "долбоёб", "долбоящер",
	"пидор", "пидорас", "пидарас", "пидр", "пидары",
	"еблан", "ебланы", "ебланить",
	// Дополнительные для демонстрации
	"еб", "ебу", "еба", "ебут", "ебешь",
	"хер", "херня", "херовый",
	"говно", "говенный",
	"дерьмо", "дерьмовый",
	"залупа", "залупка",
	"мразь", "мразота",
	"гад", "гадина",
	"тварь",
	"ублюдок",
	"выродок",
	"кретин",
	"идиот",
	"дебил",
	"тупой",
	"дурак",
}

// ContainsProfanity проверяет, содержит ли текст нецензурную лексику
func ContainsProfanity(text string) bool {
	textLower := strings.ToLower(text)
	// Убираем знаки препинания для более точной проверки
	textLower = strings.ReplaceAll(textLower, ",", " ")
	textLower = strings.ReplaceAll(textLower, ".", " ")
	textLower = strings.ReplaceAll(textLower, "!", " ")
	textLower = strings.ReplaceAll(textLower, "?", " ")
	textLower = strings.ReplaceAll(textLower, ":", " ")
	textLower = strings.ReplaceAll(textLower, ";", " ")

	words := strings.Fields(textLower)

	for _, word := range words {
		wordLower := strings.ToLower(word)
		for _, profanity := range profanityWords {
			p := strings.ToLower(profanity)
			// Считаем нецензурой только точные совпадения слов (без подстрочных совпадений),
			// чтобы избежать ложных срабатываний вроде "тебе".
			if wordLower == p {
				return true
			}
		}
	}

	return false
}

// FilterProfanity заменяет нецензурные слова на звездочки (опционально, если нужно)
func FilterProfanity(text string) string {
	words := strings.Fields(text)
	result := make([]string, 0, len(words))

	for _, word := range words {
		wordLower := strings.ToLower(word)
		found := false

		for _, profanity := range profanityWords {
			p := strings.ToLower(profanity)
			if wordLower == p {
				// Заменяем целое слово на звездочки
				stars := strings.Repeat("*", len(word))
				result = append(result, stars)
				found = true
				break
			}
		}

		if !found {
			result = append(result, word)
		}
	}

	return strings.Join(result, " ")
}

// GetProfanityWords возвращает список всех слов, на которые реагирует цензор (для демонстрации)
func GetProfanityWords() []string {
	return profanityWords
}
