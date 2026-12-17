package library

import (
	"context"
	"database/sql"
	"encoding/json"

	"backlog/domain"
	"backlog/internal/common"
)

// collection читает коллекцию с необязательными фильтрами.
func (service *Service) collection(userID, status, favorite string) (any, error) {
	const query = `select coalesce(jsonb_agg(
    data || jsonb_build_object('game_id', game_id)
    order by data->>'Status', game_id
 ), '[]')
 from entries
 where user_id = $1
   and ($2 = '' or data->>'Status' = $2)
   and ($3 = '' or data->>'Favorite' = $3)`
	return common.Query(service.db, query, userID, status, favorite)
}

// userStatistics считает личную статистику.
func (service *Service) userStatistics(userID string) (any, error) {
	const query = `select jsonb_build_object(
    'games', count(*),
    'completed', count(*) filter (where data->>'Status' = 'completed'),
    'hours', coalesce(sum((data->>'Hours')::numeric), 0)
 )
 from entries where user_id = $1`
	return common.Query(service.db, query, userID)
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

// insertEntry добавляет игру в коллекцию в текущей транзакции.
func insertEntry(tx *sql.Tx, key entryKey, data []byte) error {
	_, err := tx.Exec("insert into entries(user_id,game_id,data) values($1,$2,$3)", key.userID, key.gameID, data)
	return err
}

// updateEntry записывает изменённый прогресс в текущей транзакции.
func updateEntry(tx *sql.Tx, key entryKey, data []byte) error {
	_, err := tx.Exec("update entries set data=$3 where user_id=$1 and game_id=$2", key.userID, key.gameID, data)
	return err
}

// deleteEntry удаляет игру из коллекции в текущей транзакции.
func deleteEntry(tx *sql.Tx, key entryKey) error {
	_, err := tx.Exec("delete from entries where user_id=$1 and game_id=$2", key.userID, key.gameID)
	return err
}

// insertUser создаёт аккаунт.
func (service *Service) insertUser(name string) (any, error) {
	return common.Query(service.db, "insert into users(name) values($1) returning to_jsonb(users)", name)
}

// allUsers получает список аккаунтов.
func (service *Service) allUsers() (any, error) {
	return common.Query(service.db, "select coalesce(jsonb_agg(users order by id),'[]') from users")
}

// userByID ищет аккаунт по номеру.
func (service *Service) userByID(id string) (any, error) {
	return common.Query(service.db, "select to_jsonb(users) from users where id=$1", id)
}

// hasGame проверяет наличие игры независимо от статуса прохождения.
func (service *Service) hasGame(userID string, gameID int64) (bool, error) {
	const query = "select exists(select 1 from entries where user_id=$1 and game_id=$2)"
	var exists bool
	err := service.db.QueryRow(query, userID, gameID).Scan(&exists)
	return exists, err
}

// storeAvatar заменяет предыдущую картинку пользователя.
func (service *Service) storeAvatar(ctx context.Context, userID string, data []byte) error {
	const query = `insert into avatars(user_id,data) values($1,$2)
 on conflict(user_id) do update set data=excluded.data`
	_, err := service.db.ExecContext(ctx, query, userID, data)
	return err
}

// avatarByUser читает исходные байты изображения.
func (service *Service) avatarByUser(ctx context.Context, userID string) ([]byte, error) {
	var data []byte
	err := service.db.QueryRowContext(ctx, "select data from avatars where user_id=$1", userID).Scan(&data)
	return data, err
}
