package main

import (
	pb "backlog/api"
	"backlog/domain"
	c "backlog/internal/common"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func main() {
	db := c.DB()
	conn, e := grpc.NewClient("catalog:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if e != nil {
		log.Fatal(e)
	}
	catalog := pb.NewCatalogClient(conn)
	go publish(db)
	log.Fatal(http.ListenAndServe(":8080", routes(db, catalog)))
}
func routes(db *sql.DB, catalog pb.CatalogClient) http.Handler {
	m := http.NewServeMux()
	c.Route(m, "POST /users", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var u struct{ Name string }
		if json.NewDecoder(r.Body).Decode(&u) != nil || strings.TrimSpace(u.Name) == "" {
			return nil, errors.New("name required")
		}
		return c.Query(db, "insert into users(name) values($1) returning to_jsonb(users)", u.Name)
	})
	c.Route(m, "GET /users", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return c.Query(db, "select coalesce(jsonb_agg(users order by id),'[]') from users")
	})
	c.Route(m, "GET /users/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return c.Query(db, "select to_jsonb(users) from users where id=$1", r.PathValue("id"))
	})
	c.Route(m, "GET /users/{id}/library", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return c.Query(db, "select coalesce(jsonb_agg(data||jsonb_build_object('game_id',game_id) order by data->>'Status',game_id),'[]') from entries where user_id=$1 and ($2='' or data->>'Status'=$2) and ($3='' or data->>'Favorite'=$3)", r.PathValue("id"), r.URL.Query().Get("status"), r.URL.Query().Get("favorite"))
	})
	c.Route(m, "GET /users/{id}/stats", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return c.Query(db, "select jsonb_build_object('games',count(*),'completed',count(*) filter(where data->>'Status'='completed'),'hours',coalesce(sum((data->>'Hours')::numeric),0)) from entries where user_id=$1", r.PathValue("id"))
	})
	for _, path := range []string{"POST /users/{id}/library", "PATCH /users/{id}/library/{game}", "DELETE /users/{id}/library/{game}"} {
		c.Route(m, path, func(w http.ResponseWriter, r *http.Request) (any, error) {
			uid, e := strconv.ParseInt(r.PathValue("id"), 10, 64)
			if e != nil {
				return nil, e
			}
			gid, _ := strconv.ParseInt(r.PathValue("game"), 10, 64)
			entry := domain.Entry{Status: "planned"}
			if r.Method == "POST" {
				var body struct {
					Game int64 `json:"game_id"`
				}
				if e = json.NewDecoder(r.Body).Decode(&body); e != nil {
					return nil, e
				}
				gid = body.Game
				ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
				defer cancel()
				if _, e = catalog.GetGame(ctx, &pb.ID{Id: gid}); e != nil {
					return nil, e
				}
			}
			tx, e := db.Begin()
			if e != nil {
				return nil, e
			}
			defer tx.Rollback()
			if r.Method != "POST" {
				var raw []byte
				if e = tx.QueryRow("select data from entries where user_id=$1 and game_id=$2 for update", uid, gid).Scan(&raw); e != nil {
					return nil, e
				}
				if e = json.Unmarshal(raw, &entry); e != nil {
					return nil, e
				}
			}
			if r.Method == "PATCH" {
				if e = json.NewDecoder(r.Body).Decode(&entry); e != nil {
					return nil, e
				}
			}
			if !entry.Valid() {
				return nil, errors.New("invalid status, hours or rating")
			}
			data, _ := json.Marshal(entry)
			switch r.Method {
			case "POST":
				_, e = tx.Exec("insert into entries values($1,$2,$3)", uid, gid, data)
			case "PATCH":
				_, e = tx.Exec("update entries set data=$3 where user_id=$1 and game_id=$2", uid, gid, data)
			case "DELETE":
				_, e = tx.Exec("delete from entries where user_id=$1 and game_id=$2", uid, gid)
				data = []byte("null")
			}
			if e != nil {
				return nil, e
			}
			_, e = tx.Exec("insert into outbox(user_id,game_id,data) values($1,$2,$3)", uid, gid, data)
			if e != nil {
				return nil, e
			}
			return json.RawMessage(data), tx.Commit()
		})
	}
	c.Route(m, "GET /users/{id}/recommendations", func(w http.ResponseWriter, r *http.Request) (any, error) {
		gid, e := strconv.ParseInt(r.URL.Query().Get("game_id"), 10, 64)
		if e != nil {
			return nil, e
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		matches, e := catalog.FindSimilarGames(ctx, &pb.ID{Id: gid})
		if e != nil {
			return nil, e
		}
		out := []*pb.Match{}
		for _, x := range matches.Items {
			var exists bool
			e = db.QueryRow("select exists(select 1 from entries where user_id=$1 and game_id=$2)", r.PathValue("id"), x.Game.Id).Scan(&exists)
			if e != nil {
				return nil, e
			}
			if !exists {
				out = append(out, x)
				if len(out) == 5 {
					break
				}
			}
		}
		return out, nil
	})
	return m
}
func publish(db *sql.DB) {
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
