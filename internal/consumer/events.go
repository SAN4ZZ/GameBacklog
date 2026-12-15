package consumer

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"backlog/internal/store"
	"github.com/segmentio/kafka-go"
)

type Reader interface {
	FetchMessage(context.Context) (kafka.Message, error)
	CommitMessages(context.Context, ...kafka.Message) error
}

// Run читает изменения библиотеки. Получение подтверждаем только после записи в базу каталога.
func Run(db store.Pool) {

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:                []string{"kafka:9092"},
		Topic:                  "library.entry.changed",
		GroupID:                "catalog",
		WatchPartitionChanges:  true,
		PartitionWatchInterval: 3 * time.Second,
	})
	consume(context.Background(), db, reader)
}

func consume(ctx context.Context, db store.Pool, reader Reader) {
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
func applyEvent(db store.Pool, data []byte) error {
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
