package main

import (
	pb "backlog/api"
	"context"
	"github.com/DATA-DOG/go-sqlmock"
	"google.golang.org/grpc"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeCatalog struct{ pb.CatalogClient }

func (fakeCatalog) GetGame(context.Context, *pb.ID, ...grpc.CallOption) (*pb.Game, error) {
	return &pb.Game{Id: 1}, nil
}
func (fakeCatalog) FindSimilarGames(context.Context, *pb.ID, ...grpc.CallOption) (*pb.Matches, error) {
	return &pb.Matches{Items: []*pb.Match{{Game: &pb.Game{Id: 1}}, {Game: &pb.Game{Id: 2}}}}, nil
}
func TestLibrary(t *testing.T) {
	db, m, e := sqlmock.New()
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	h := routes(db, fakeCatalog{})
	call := func(method, path, body string, status int, want string) {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != status || !strings.Contains(w.Body.String(), want) {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
	}
	for _, p := range []string{"/users", "/users/1", "/users/1/library?status=planned", "/users/1/stats"} {
		m.ExpectQuery("select").WillReturnRows(sqlmock.NewRows([]string{"json"}).AddRow("[]"))
		call("GET", p, "", 200, "[]")
	}
	call("POST", "/users", "{}", 400, "name")
	m.ExpectQuery("insert into users").WithArgs("Alex").WillReturnRows(sqlmock.NewRows([]string{"json"}).AddRow(`{"name":"Alex"}`))
	call("POST", "/users", `{"name":"Alex"}`, 200, "Alex")
	for _, method := range []string{"POST", "PATCH", "DELETE"} {
		m.ExpectBegin()
		p := "/users/1/library"
		body := `{"game_id":1}`
		if method != "POST" {
			p += "/1"
			body = `{"Status":"completed"}`
			m.ExpectQuery("select data").WillReturnRows(sqlmock.NewRows([]string{"data"}).AddRow(`{"Status":"planned"}`))
		}
		m.ExpectExec(map[string]string{"POST": "insert into entries", "PATCH": "update entries", "DELETE": "delete from entries"}[method]).WillReturnResult(sqlmock.NewResult(1, 1))
		m.ExpectExec("insert into outbox").WillReturnResult(sqlmock.NewResult(1, 1))
		m.ExpectCommit()
		call(method, p, body, 200, map[string]string{"POST": "planned", "PATCH": "completed", "DELETE": "null"}[method])
	}
	m.ExpectBegin()
	m.ExpectQuery("select data").WillReturnRows(sqlmock.NewRows([]string{"data"}).AddRow(`{"Status":"planned"}`))
	m.ExpectRollback()
	call("PATCH", "/users/1/library/1", `{"Rating":11}`, 400, "invalid")
	for _, v := range []bool{true, false} {
		m.ExpectQuery("select exists").WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(v))
	}
	call("GET", "/users/1/recommendations?game_id=42", "", 200, `"id":2`)
	if e = m.ExpectationsWereMet(); e != nil {
		t.Fatal(e)
	}
}
