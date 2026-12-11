package consumer

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/segmentio/kafka-go"
	"log"
	"time"
)

func Run(db *sql.DB) {
	ctx := context.Background()
	k := kafka.NewReader(kafka.ReaderConfig{Brokers: []string{"kafka:9092"}, Topic: "library.entry.changed", GroupID: "catalog", WatchPartitionChanges: true, PartitionWatchInterval: 3 * time.Second})
	for {
		msg, e := k.FetchMessage(ctx)
		if e != nil {
			log.Print(e)
			time.Sleep(time.Second)
			continue
		}
		var ev struct {
			User, Game, Version int64
			Data                json.RawMessage
		}
		if e = json.Unmarshal(msg.Value, &ev); e != nil {
			log.Fatal(e)
		}
		_, e = db.Exec("insert into projection values($1,$2,$3,$4) on conflict(user_id,game_id) do update set version=excluded.version,data=excluded.data where projection.version<excluded.version", ev.User, ev.Game, ev.Version, ev.Data)
		if e != nil {
			log.Fatal(e)
		}
		if e = k.CommitMessages(ctx, msg); e != nil {
			log.Fatal(e)
		}
	}
}
