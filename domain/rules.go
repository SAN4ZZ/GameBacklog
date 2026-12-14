package domain

import "strings"

// Score даёт три балла за общий жанр и один за каждый уникальный общий тег.
// Вместе с суммой возвращаем причины совпадения для карточки рекомендации.
func Score(genre, candidateGenre string, tags, candidateTags []string) (int, []string) {
	points := 0
	var reasons []string
	if genre != "" && strings.EqualFold(genre, candidateGenre) {
		points += 3
		reasons = append(reasons, "Жанр: "+genre)
	}
	remainingTags := make(map[string]bool)
	for _, tag := range tags {
		remainingTags[strings.ToLower(tag)] = true
	}
	for _, tag := range candidateTags {
		key := strings.ToLower(tag)
		if key == "" || !remainingTags[key] {
			continue
		}
		points++
		reasons = append(reasons, tag)
		delete(remainingTags, key)
	}
	return points, reasons
}

// Entry хранит данные о прохождении. nil в Rating означает, что оценку ещё не поставили.
type Entry struct {
	Status   string
	Hours    float64
	Rating   *int
	Favorite bool
}

// Valid проверяет статус, неотрицательное время и необязательную оценку от 1 до 10.
func (entry Entry) Valid() bool {
	switch entry.Status {
	case "planned", "playing", "completed", "dropped":
	// Допустимые статусы из формы библиотеки.
	default:
		return false
	}
	if entry.Hours < 0 {
		return false
	}
	if entry.Rating == nil {
		return true
	}
	rating := *entry.Rating
	return rating >= 1 && rating <= 10
}
