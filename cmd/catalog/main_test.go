package main

import (
	pb "backlog/api"
	"context"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/redis/go-redis/v9"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCatalog(t *testing.T) {
	db, m, e := sqlmock.New()
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	h := routes(db)
	for _, c := range []struct{ method, path, body, sql string }{{"GET", "/games", "", "select"}, {"GET", "/games/1", "", "select"}, {"POST", "/games", `{"title":"Test","genre":"RPG"}`, "insert"}, {"PATCH", "/games/1", `{"genre":"RPG"}`, "update"}, {"GET", "/games/1/stats", "", "select"}} {
		m.ExpectQuery(c.sql).WillReturnRows(sqlmock.NewRows([]string{"json"}).AddRow(`{"id":1}`))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(c.method, c.path, strings.NewReader(c.body)))
		if w.Code != 200 || !strings.Contains(w.Body.String(), "id") {
			t.Fatal(w.Body.String())
		}
	}
	s := catalog{db: db, cache: redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1, DialTimeout: time.Millisecond})}
	game := func() {
		m.ExpectQuery("select data").WithArgs(int64(1)).WillReturnRows(sqlmock.NewRows([]string{"data"}).AddRow(`{"genre":"RPG","tags":["city"]}`))
	}
	game()
	g, e := s.GetGame(context.Background(), &pb.ID{Id: 1})
	if e != nil || g.Id != 1 {
		t.Fatal(g, e)
	}
	game()
	m.ExpectQuery("select revision").WillReturnRows(sqlmock.NewRows([]string{"revision"}).AddRow("1"))
	m.ExpectQuery("select id,data").WillReturnRows(sqlmock.NewRows([]string{"id", "data"}).AddRow(2, `{"genre":"other","tags":["city"]}`).AddRow(3, `{"genre":"RPG"}`).AddRow(4, `{"genre":"other"}`))
	r, e := s.FindSimilarGames(context.Background(), &pb.ID{Id: 1})
	if e != nil || len(r.Items) != 2 || r.Items[0].Game.Id != 3 {
		t.Fatal(r, e)
	}
	if e = m.ExpectationsWereMet(); e != nil {
		t.Fatal(e)
	}
}
