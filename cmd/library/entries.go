package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	pb "backlog/api"
	"backlog/domain"
)

// Пара номеров однозначно определяет запись в личной библиотеке.
type entryKey struct {
	userID int64
	gameID int64
}

// addGame проверяет игру через gRPC до открытия транзакции, чтобы не занимать базу ожиданием.
func (service *library) addGame(request *http.Request) (any, error) {
	userID, err := strconv.ParseInt(request.PathValue("id"), 10, 64)
	if err != nil {
		return nil, err
	}
	var body struct {
		GameID int64 `json:"game_id"`
	}
	err = json.NewDecoder(request.Body).Decode(&body)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(request.Context(), 3*time.Second)
	defer cancel()
	_, err = service.catalog.GetGame(ctx, &pb.ID{Id: body.GameID})
	if err != nil {
		return nil, err
	}

	key := entryKey{userID: userID, gameID: body.GameID}
	entry := domain.Entry{Status: "planned"}
	data, err := json.Marshal(entry)
	if err != nil {
		return nil, err
	}

	tx, err := service.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	_, err = tx.Exec("insert into entries(user_id,game_id,data) values($1,$2,$3)", key.userID, key.gameID, data)
	if err != nil {
		return nil, err
	}
	return commitWithEvent(tx, key, data)
}

// updateGame накладывает поля из PATCH поверх старой записи. Пропущенные поля сохраняются.
func (service *library) updateGame(request *http.Request) (any, error) {
	key, err := keyFromPath(request)
	if err != nil {
		return nil, err
	}
	tx, err := service.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	entry, err := loadForUpdate(tx, key)
	if err != nil {
		return nil, err
	}
	err = json.NewDecoder(request.Body).Decode(&entry)
	if err != nil {
		return nil, err
	}
	if !entry.Valid() {
		return nil, errors.New("invalid status, hours or rating")
	}

	data, err := json.Marshal(entry)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec("update entries set data=$3 where user_id=$1 and game_id=$2", key.userID, key.gameID, data)
	if err != nil {
		return nil, err
	}
	return commitWithEvent(tx, key, data)
}

// removeGame удаляет запись и передаёт каталогу JSON null вместо прежней оценки и статуса.
func (service *library) removeGame(request *http.Request) (any, error) {
	key, err := keyFromPath(request)
	if err != nil {
		return nil, err
	}
	tx, err := service.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	entry, err := loadForUpdate(tx, key)
	if err != nil {
		return nil, err
	}
	if !entry.Valid() {
		return nil, errors.New("invalid status, hours or rating")
	}
	_, err = tx.Exec("delete from entries where user_id=$1 and game_id=$2", key.userID, key.gameID)
	if err != nil {
		return nil, err
	}
	return commitWithEvent(tx, key, []byte("null"))
}

// keyFromPath читает оба номера из адреса /users/{id}/library/{game}.
func keyFromPath(request *http.Request) (entryKey, error) {
	userID, err := strconv.ParseInt(request.PathValue("id"), 10, 64)
	if err != nil {
		return entryKey{}, err
	}
	gameID, err := strconv.ParseInt(request.PathValue("game"), 10, 64)
	return entryKey{userID: userID, gameID: gameID}, err
}

// loadForUpdate блокирует запись до конца транзакции, чтобы два изменения не затёрли друг друга.
func loadForUpdate(tx *sql.Tx, key entryKey) (domain.Entry, error) {
	const query = "select data from entries where user_id=$1 and game_id=$2 for update"
	var data []byte
	var entry domain.Entry
	err := tx.QueryRow(query, key.userID, key.gameID).Scan(&data)
	if err != nil {
		return entry, err
	}
	err = json.Unmarshal(data, &entry)
	return entry, err
}

// commitWithEvent сохраняет изменение и событие вместе. Позже publisher отправит событие в Kafka.
// Если до Commit произошла ошибка, отложенный Rollback отменит обе записи. После Commit он ничего не меняет.
func commitWithEvent(tx *sql.Tx, key entryKey, data []byte) (any, error) {
	const query = "insert into outbox(user_id,game_id,data) values($1,$2,$3)"
	_, err := tx.Exec(query, key.userID, key.gameID, data)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(data), tx.Commit()
}
