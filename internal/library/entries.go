package library

import (
	"context"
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
func (service *Service) addGame(request *http.Request) (any, error) {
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
	err = insertEntry(tx, key, data)
	if err != nil {
		return nil, err
	}
	return commitWithEvent(tx, key, data)
}

// updateGame накладывает поля из PATCH поверх старой записи. Пропущенные поля сохраняются.
func (service *Service) updateGame(request *http.Request) (any, error) {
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
	err = updateEntry(tx, key, data)
	if err != nil {
		return nil, err
	}
	return commitWithEvent(tx, key, data)
}

// removeGame удаляет запись и передаёт каталогу JSON null вместо прежней оценки и статуса.
func (service *Service) removeGame(request *http.Request) (any, error) {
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
	err = deleteEntry(tx, key)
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
