package domain

import "testing"

// TestScore проверяет вес жанра и общий тег, записанный дважды в разном регистре.
func TestScore(t *testing.T) {
	cases := []struct {
		genre string
		tags  []string
		want  int
	}{
		{"rpg", []string{"CITY", "city"}, 4},
		{"action", nil, 0},
		{"action", []string{"city"}, 1},
	}
	for _, test := range cases {
		score, reasons := Score("RPG", test.genre, []string{"city"}, test.tags)
		if score != test.want || (score == 0 && len(reasons) > 0) {
			t.Errorf("жанр %s, теги %v: получили %d (%v), ожидали %d", test.genre, test.tags, score, reasons, test.want)
		}
	}
}

// TestEntry проверяет допустимые статусы, отсутствие оценки и запрет отрицательного времени.
func TestEntry(t *testing.T) {
	for _, status := range []string{"planned", "playing", "completed", "dropped", "bad"} {
		entry := Entry{Status: status}
		if entry.Valid() != (status != "bad") {
			t.Errorf("статус %s", status)
		}
	}
	entry := Entry{Status: "planned", Hours: -1}
	if entry.Valid() {
		t.Error("нельзя указать отрицательное время")
	}
}

// TestRating проверяет обе границы шкалы оценок.
func TestRating(t *testing.T) {
	for _, rating := range []int{0, 1, 10, 11} {
		entry := Entry{Status: "playing", Rating: &rating}
		want := rating >= 1 && rating <= 10
		if entry.Valid() != want {
			t.Errorf("оценка %d", rating)
		}
	}
}
