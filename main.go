package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL not set")
	}
	var db *sql.DB
	for i := 0; i < 30; i++ {
		var err error
		db, err = sql.Open("postgres", dsn)
		if err == nil {
			err = db.Ping()
		}
		if err == nil {
			break
		}
		log.Printf("waiting for db (try %d/30): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS hits (id SERIAL PRIMARY KEY, ts TIMESTAMPTZ DEFAULT NOW())`); err != nil {
		log.Fatal("create table:", err)
	}
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	http.HandleFunc("/hit", func(w http.ResponseWriter, r *http.Request) {
		var id int
		err := db.QueryRow(`INSERT INTO hits DEFAULT VALUES RETURNING id`).Scan(&id)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		var count int
		_ = db.QueryRow(`SELECT count(*) FROM hits`).Scan(&count)
		json.NewEncoder(w).Encode(map[string]any{"id": id, "total": count, "host": os.Getenv("HOSTNAME")})
	})
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("listening on :%s", port)
	http.ListenAndServe(":"+port, nil)
}
