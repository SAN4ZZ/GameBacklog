package publisher

import (
	"context"
	"database/sql"
	"log"
	"time"

	"backlog/internal/store"
	"github.com/segmentio/kafka-go"
)

type Writer interface {
	WriteMessages(context.Context, ...kafka.Message) error
}

// Run проверяет очередь outbox. Когда очередь пуста или Kafka недоступна, ждёт секунду.
func Run(db store.Pool) {
	writer := &kafka.Writer{
		Addr:                   kafka.TCP("kafka:9092"),
		Topic:                  "library.entry.changed",
		RequiredAcks:           kafka.RequireAll,
		AllowAutoTopicCreation: true,
	}
	for {
		err := sendNext(db, writer)
		if err == nil {
			continue
		}
		if err != sql.ErrNoRows {
			log.Print(err)
		}
		time.Sleep(time.Second)
	}
}

// sendNext удаляет событие только после подтверждения Kafka. Номер записи служит версией.
func sendNext(db store.Pool, writer Writer) error {
	const query = `select id, jsonb_build_object(
   'Version', id, 'User', user_id, 'Game', game_id, 'Data', data
 )
 from outbox order by id limit 1`
	var eventID int64
	var data []byte
	err := db.QueryRow(query).Scan(&eventID, &data)
	if err != nil {
		return err
	}

	message := kafka.Message{Value: data}
	err = writer.WriteMessages(context.Background(), message)
	if err != nil {
		return err
	}
	_, err = db.Exec("delete from outbox where id=$1", eventID)
	return err
}
