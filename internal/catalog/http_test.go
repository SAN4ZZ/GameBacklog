package catalog

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	pb "backlog/api"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/redis/go-redis/v9"
)

// TestCatalog проверяет пять маршрутов каталога на тестовой базе.
func TestCatalog(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	handler := New(db, unavailableCache{}).Routes()
	cases := []struct{ method, path, body, sql string }{
		{"GET", "/games", "", "select"},
		{"GET", "/games/1", "", "select"},
		{"POST", "/games", `{"title":"Test","genre":"RPG"}`, "insert"},
		{"PATCH", "/games/1", `{"genre":"RPG"}`, "update"},
		{"GET", "/games/1/stats", "", "select"},
	}
	for _, test := range cases {
		mock.ExpectQuery(test.sql).WillReturnRows(sqlmock.NewRows([]string{"json"}).
			AddRow(`{"id":1}`))
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(test.method, test.path, strings.NewReader(test.body)))
		if w.Code != 200 || !strings.Contains(w.Body.String(), "id") {
			t.Fatal(w.Body.String())
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// TestSimilarGames проверяет подбор и порядок игр при недоступном Redis.
func TestSimilarGames(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	service := New(db, unavailableCache{})
	// Оба вызова начинают с чтения одной и той же игры.
	expectGame := func() {
		mock.ExpectQuery("select data").WithArgs(int64(1)).WillReturnRows(sqlmock.NewRows([]string{"data"}).
			AddRow(`{"genre":"RPG","tags":["city"]}`))
	}
	expectGame()
	game, err := service.GetGame(context.Background(), &pb.ID{Id: 1})
	if err != nil || game.Id != 1 {
		t.Fatal(game, err)
	}
	expectGame()
	mock.ExpectQuery("select revision").WillReturnRows(sqlmock.NewRows([]string{"revision"}).
		AddRow("1"))
	mock.ExpectQuery("select id,data").WillReturnRows(sqlmock.NewRows([]string{"id", "data"}).
		AddRow(2, `{"genre":"other","tags":["city"]}`).
		AddRow(3, `{"genre":"RPG"}`).
		AddRow(4, `{"genre":"other"}`))
	matches, err := service.FindSimilarGames(context.Background(), &pb.ID{Id: 1})
	if err != nil || len(matches.Items) != 2 || matches.Items[0].Game.Id != 3 {
		t.Fatal(matches, err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

type unavailableCache struct{}

func (unavailableCache) Get(context.Context, string) *redis.StringCmd {
	return redis.NewStringResult("", context.DeadlineExceeded)
}

func (unavailableCache) Set(context.Context, string, any, time.Duration) *redis.StatusCmd {
	return redis.NewStatusResult("", context.DeadlineExceeded)
}
