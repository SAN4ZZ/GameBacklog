package domain

import "testing"

func TestScore(t *testing.T) {
	for _, c := range []struct {
		g    string
		tags []string
		n    int
	}{{"rpg", []string{"CITY", "city"}, 4}, {"action", nil, 0}, {"action", []string{"city"}, 1}} {
		n, r := Score("RPG", c.g, []string{"city"}, c.tags)
		if n != c.n || (n == 0 && len(r) > 0) {
			t.Fatal(n, r)
		}
	}
}
func TestEntry(t *testing.T) {
	for _, s := range []string{"planned", "playing", "completed", "dropped", "bad"} {
		for _, v := range []int{0, 1, 10, 11} {
			e := Entry{Status: s, Rating: &v}
			if e.Valid() != (s != "bad" && v >= 1 && v <= 10) {
				t.Fatal(e)
			}
		}
	}
	if !(Entry{Status: "planned"}).Valid() || (Entry{Status: "planned", Hours: -1}).Valid() {
		t.Fatal("hours")
	}
}
