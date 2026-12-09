package main

import (
	pb "backlog/api"
	"backlog/domain"
	c "backlog/internal/common"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"
	"log"
	"net"
	"net/http"
	"sort"
	"strings"
	"time"
)

type catalog struct {
	pb.UnimplementedCatalogServer
	db    *sql.DB
	cache *redis.Client
}

func (s *catalog) get(id int64) (*pb.Game, error) {
	var b []byte
	e := s.db.QueryRow("select data from games where id=$1", id).Scan(&b)
	if e != nil {
		return nil, e
	}
	g := new(pb.Game)
	e = json.Unmarshal(b, g)
	g.Id = id
	return g, e
}
func (s *catalog) GetGame(ctx context.Context, id *pb.ID) (*pb.Game, error) { return s.get(id.Id) }
func (s *catalog) FindSimilarGames(ctx context.Context, id *pb.ID) (*pb.Matches, error) {
	g, e := s.get(id.Id)
	if e != nil {
		return nil, e
	}
	var version string
	if e = s.db.QueryRow("select revision::text from catalog_version").Scan(&version); e != nil {
		return nil, e
	}
	key := version + ":" + id.String()
	res := new(pb.Matches)
	if b, e := s.cache.Get(ctx, key).Bytes(); e == nil && json.Unmarshal(b, res) == nil {
		return res, nil
	}
	rows, e := s.db.QueryContext(ctx, "select id,data from games where id<>$1 order by id", id.Id)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	for rows.Next() {
		var b []byte
		var n int64
		if e = rows.Scan(&n, &b); e != nil {
			return nil, e
		}
		x := new(pb.Game)
		if e = json.Unmarshal(b, x); e != nil {
			return nil, e
		}
		x.Id = n
		p, r := domain.Score(g.Genre, x.Genre, g.Tags, x.Tags)
		if p > 0 {
			res.Items = append(res.Items, &pb.Match{Game: x, Score: int32(p), Reasons: r})
		}
	}
	if e = rows.Err(); e != nil {
		return nil, e
	}
	sort.SliceStable(res.Items, func(i, j int) bool { return res.Items[i].Score > res.Items[j].Score })
	b, _ := json.Marshal(res)
	s.cache.Set(ctx, key, b, time.Minute)
	return res, nil
}
func main() {
	db := c.DB()
	s := &catalog{db: db, cache: redis.NewClient(&redis.Options{Addr: "redis:6379"})}
	l, e := net.Listen("tcp", ":50051")
	if e != nil {
		log.Fatal(e)
	}
	srv := grpc.NewServer()
	pb.RegisterCatalogServer(srv, s)
	go srv.Serve(l)
	go consume(db)
	log.Fatal(http.ListenAndServe(":8080", routes(db)))
}
func routes(db *sql.DB) http.Handler {
	m := http.NewServeMux()
	c.Route(m, "GET /games", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return c.Query(db, "select coalesce(jsonb_agg(data||jsonb_build_object('id',id) order by id),'[]') from games where data->>'title' ilike '%'||$1||'%'", r.URL.Query().Get("q"))
	})
	c.Route(m, "GET /games/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return c.Query(db, "select data||jsonb_build_object('id',id) from games where id=$1", r.PathValue("id"))
	})
	for _, p := range []string{"POST /games", "PATCH /games/{id}"} {
		c.Route(m, p, func(w http.ResponseWriter, r *http.Request) (any, error) {
			var b json.RawMessage
			var g pb.Game
			if json.NewDecoder(r.Body).Decode(&b) != nil || json.Unmarshal(b, &g) != nil {
				return nil, errors.New("invalid game")
			}
			if r.Method == "POST" {
				if strings.TrimSpace(g.Title) == "" || g.Genre == "" {
					return nil, errors.New("title and genre required")
				}
				return c.Query(db, "insert into games(data) values($1) returning data||jsonb_build_object('id',id)", b)
			}
			return c.Query(db, "update games set data=data||$1::jsonb where id=$2 returning data||jsonb_build_object('id',id)", b, r.PathValue("id"))
		})
	}
	c.Route(m, "GET /games/{id}/stats", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return c.Query(db, "select jsonb_build_object('completed',count(*) filter(where data->>'Status'='completed'),'average_rating',avg((data->>'Rating')::int)) from projection where game_id=$1", r.PathValue("id"))
	})
	return m
}
func consume(db *sql.DB) {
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
