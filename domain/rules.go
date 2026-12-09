package domain

import "strings"

func Score(genre, other string, tags, candidates []string) (int, []string) {
	points := 0
	var reasons []string
	if strings.EqualFold(genre, other) && genre != "" {
		points = 3
		reasons = append(reasons, "Жанр: "+genre)
	}
	set := map[string]bool{}
	for _, t := range tags {
		set[strings.ToLower(t)] = true
	}
	for _, t := range candidates {
		k := strings.ToLower(t)
		if k != "" && set[k] {
			points++
			reasons = append(reasons, t)
			delete(set, k)
		}
	}
	return points, reasons
}

type Entry struct {
	Status   string
	Hours    float64
	Rating   *int
	Favorite bool
}

func (e Entry) Valid() bool {
	return (e.Status == "planned" || e.Status == "playing" || e.Status == "completed" || e.Status == "dropped") && e.Hours >= 0 && (e.Rating == nil || (*e.Rating >= 1 && *e.Rating <= 10))
}
