// Package main is a tiny API that counts hits in both postgres and redis.
// All connection settings come from variables exported by mise daemons.
package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()

	db, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	opt, err := redis.ParseURL(os.Getenv("REDIS_URL"))
	if err != nil {
		log.Fatal(err)
	}
	rdb := redis.NewClient(opt)
	defer rdb.Close()

	http.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ping(r.Context()); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		if err := rdb.Ping(r.Context()).Err(); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok\n"))
	})

	// GET /counts reads both counters without changing them.
	http.HandleFunc("GET /counts", func(w http.ResponseWriter, r *http.Request) {
		var pgHits int64
		if err := db.QueryRow(r.Context(),
			"SELECT n FROM counter WHERE id = 1").Scan(&pgHits); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		redisHits, err := rdb.Get(r.Context(), "hits").Int64()
		if err != nil && err != redis.Nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeCounts(w, pgHits, redisHits)
	})

	// POST /hits increments both counters and returns the new values.
	http.HandleFunc("POST /hits", func(w http.ResponseWriter, r *http.Request) {
		var pgHits int64
		if err := db.QueryRow(r.Context(),
			"UPDATE counter SET n = n + 1 WHERE id = 1 RETURNING n").Scan(&pgHits); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		redisHits, err := rdb.Incr(r.Context(), "hits").Result()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeCounts(w, pgHits, redisHits)
	})

	addr := "127.0.0.1:" + os.Getenv("API_PORT")
	log.Printf("listening on %s (cors origin %q)", addr, os.Getenv("CORS_ORIGIN"))
	log.Fatal(http.ListenAndServe(addr, cors(os.Getenv("CORS_ORIGIN"), http.DefaultServeMux)))
}

// cors lets the web app at origin call this API from the browser.
// An empty origin allows no cross-origin requests.
func cors(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin != "" && r.Header.Get("Origin") == origin {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Methods", "GET, POST")
			h.Set("Access-Control-Allow-Headers", "Content-Type")
			h.Add("Vary", "Origin")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func writeCounts(w http.ResponseWriter, pgHits, redisHits int64) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"api_port":      os.Getenv("API_PORT"),
		"pg_port":       os.Getenv("PGPORT"),
		"redis_url":     os.Getenv("REDIS_URL"),
		"postgres_hits": pgHits,
		"redis_hits":    redisHits,
	})
}
