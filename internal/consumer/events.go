package consumer

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

// Run читает изменения библиотеки. Получение подтверждаем только после записи в базу каталога.
func Run(db *sql.DB) {
	ctx := context.Background()
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:                []string{"kafka:9092"},
		Topic:                  "library.entry.changed",
		GroupID:                "catalog",
		WatchPartitionChanges:  true,
		PartitionWatchInterval: 3 * time.Second,
	})
	for {
		message, err := reader.FetchMessage(ctx)
		if err != nil {
			log.Print(err)
			time.Sleep(time.Second)
			continue
		}
		// После аварийного выхода Compose перезапустит каталог и Kafka снова выдаст неподтверждённое сообщение.
		if err := applyEvent(db, message.Value); err != nil {
			log.Fatal(err)
		}
		if err := reader.CommitMessages(ctx, message); err != nil {
			log.Fatal(err)
		}
	}
}

// applyEvent хранит последнюю версию записи для пары пользователь–игра.
// Условие where защищает статистику от повторных и запоздавших сообщений.
func applyEvent(db *sql.DB, data []byte) error {
	var event struct {
		User    int64
		Game    int64
		Version int64
		Data    json.RawMessage
	}
	if err := json.Unmarshal(data, &event); err != nil {
		return err
	}
	const query = `insert into projection(user_id,game_id,version,data) values($1,$2,$3,$4)
 on conflict(user_id,game_id) do update
 set version=excluded.version, data=excluded.data
 where projection.version < excluded.version`
	_, err := db.Exec(query, event.User, event.Game, event.Version, event.Data)
	return err
}
