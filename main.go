package main

import (
	"database/sql"
	"fmt"
	"net/http"

	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

func main() {
	db, _ := sql.Open("postgres", "postgres://postgres:postgres@localhost:5432/mydb?sslmode=disable")
	defer db.Close()
	postgresStorage := NewPostgresStorage(db)

	redisClient := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer redisClient.Close()
	redisStorage := NewRedisStorage(redisClient)

	getStorage := func(r *http.Request) Storage {
		if r.URL.Query().Get("db") == "redis" {
			return redisStorage
		}
		return postgresStorage
	}

	// GET /get?key=mykey&db={db}
	http.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
		storage := getStorage(r)
		key := r.URL.Query().Get("key")
		value, err := storage.Get(key)
		if err != nil {
			http.Error(w, "Key not found", http.StatusNotFound)
			return
		}
		w.Write(value)
	})

	// POST /set?key=mykey&value=myvalue&db={db}
	http.HandleFunc("/set", func(w http.ResponseWriter, r *http.Request) {
		storage := getStorage(r)
		key := r.URL.Query().Get("key")
		value := r.URL.Query().Get("value")
		err := storage.Store(key, []byte(value))
		if err != nil {
			http.Error(w, "Failed to store", http.StatusInternalServerError)
			return
		}
		w.Write([]byte("OK"))
	})

	// DELETE /delete?key=mykey&db={db}
	http.HandleFunc("/delete", func(w http.ResponseWriter, r *http.Request) {
		storage := getStorage(r)
		key := r.URL.Query().Get("key")
		err := storage.Delete(key)
		if err != nil {
			http.Error(w, "Failed to delete", http.StatusInternalServerError)
			return
		}
		w.Write([]byte("OK"))
	})

	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

type Storage interface {
	Store(key string, value []byte) error
	Get(key string) ([]byte, error)
	Delete(key string) error
}
