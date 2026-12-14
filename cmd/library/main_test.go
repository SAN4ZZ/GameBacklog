package main

import (
	pb "backlog/api"
	"context"
	"errors"
	"github.com/DATA-DOG/go-sqlmock"
	"google.golang.org/grpc"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeCatalog struct{ pb.CatalogClient }

// GetGame имитирует успешную проверку игры без запуска каталога.
func (fakeCatalog) GetGame(context.Context, *pb.ID, ...grpc.CallOption) (*pb.Game, error) {
	return &pb.Game{Id: 1}, nil
}

// FindSimilarGames предлагает две игры, первая уже есть у пользователя.
func (fakeCatalog) FindSimilarGames(context.Context, *pb.ID, ...grpc.CallOption) (*pb.Matches, error) {
	return &pb.Matches{Items: []*pb.Match{{Game: &pb.Game{Id: 1}}, {Game: &pb.Game{Id: 2}}}}, nil
}

// TestLibrary проверяет HTTP-запросы и порядок операций с базой.
func TestLibrary(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	handler := routes(db, fakeCatalog{})
	// Отправляем запрос прямо в обработчик и проверяем код и текст ответа.
	call := func(method, path, body string, status int, want string) {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != status || !strings.Contains(w.Body.String(), want) {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
	}
	for _, path := range []string{"/users", "/users/1", "/users/1/library?status=planned", "/users/1/stats"} {
		mock.ExpectQuery("select").WillReturnRows(sqlmock.NewRows([]string{"json"}).AddRow("[]"))
		call("GET", path, "", 200, "[]")
	}
	call("POST", "/users", "{}", 400, "name")
	mock.ExpectQuery("insert into users").WithArgs("Alex").WillReturnRows(sqlmock.NewRows([]string{"json"}).AddRow(`{"name":"Alex"}`))
	call("POST", "/users", `{"name":"Alex"}`, 200, "Alex")
	// Каждое изменение должно сохранить и запись, и событие в одной транзакции.
	result := sqlmock.NewResult(1, 1)
	mock.ExpectBegin()
	mock.ExpectExec("insert into entries").WillReturnResult(result)
	mock.ExpectExec("insert into outbox").WillReturnResult(result)
	mock.ExpectCommit()
	call("POST", "/users/1/library", `{"game_id":1}`, 200, "planned")

	mock.ExpectBegin()
	mock.ExpectQuery("select data").WillReturnRows(sqlmock.NewRows([]string{"data"}).AddRow(`{"Status":"planned","Hours":3}`))
	mock.ExpectExec("update entries").WillReturnResult(result)
	mock.ExpectExec("insert into outbox").WillReturnResult(result)
	mock.ExpectCommit()
	call("PATCH", "/users/1/library/1", `{"Status":"completed"}`, 200, `"Status":"completed","Hours":3`)

	mock.ExpectBegin()
	mock.ExpectQuery("select data").WillReturnRows(sqlmock.NewRows([]string{"data"}).AddRow(`{"Status":"completed"}`))
	mock.ExpectExec("delete from entries").WillReturnResult(result)
	mock.ExpectExec("insert into outbox").WillReturnResult(result)
	mock.ExpectCommit()
	call("DELETE", "/users/1/library/1", "", 200, "null")

	// При недопустимой оценке транзакция должна откатиться.
	mock.ExpectBegin()
	mock.ExpectQuery("select data").WillReturnRows(sqlmock.NewRows([]string{"data"}).AddRow(`{"Status":"planned"}`))
	mock.ExpectRollback()
	call("PATCH", "/users/1/library/1", `{"Rating":11}`, 400, "invalid")
	// Если очередь недоступна, сама игра тоже не должна сохраниться.
	mock.ExpectBegin()
	mock.ExpectExec("insert into entries").WillReturnResult(result)
	mock.ExpectExec("insert into outbox").WillReturnError(errors.New("outbox unavailable"))
	mock.ExpectRollback()
	call("POST", "/users/1/library", `{"game_id":1}`, 400, "outbox unavailable")

	for _, alreadyAdded := range []bool{true, false} {
		mock.ExpectQuery("select exists").WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(alreadyAdded))
	}
	call("GET", "/users/1/recommendations?game_id=42", "", 200, `"id":2`)
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
