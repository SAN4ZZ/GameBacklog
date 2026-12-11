package publisher

import (
	"context"
	"database/sql"
	"github.com/segmentio/kafka-go"
	"log"
	"time"
)

func Run(db *sql.DB) {
	w := &kafka.Writer{Addr: kafka.TCP("kafka:9092"), Topic: "library.entry.changed", RequiredAcks: kafka.RequireAll, AllowAutoTopicCreation: true}
	for {
		var id int64
		var b []byte
		e := db.QueryRow("select id,jsonb_build_object('Version',id,'User',user_id,'Game',game_id,'Data',data) from outbox order by id limit 1").Scan(&id, &b)
		if e == nil {
			e = w.WriteMessages(context.Background(), kafka.Message{Value: b})
			if e == nil {
				_, e = db.Exec("delete from outbox where id=$1", id)
			}
		}
		if e != nil {
			if e != sql.ErrNoRows {
				log.Print(e)
			}
			time.Sleep(time.Second)
		}
	}
}
