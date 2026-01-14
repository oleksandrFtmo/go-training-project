package main

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
)

type PostgresStorage struct {
	db *sql.DB
}

func NewPostgresStorage(db *sql.DB) Storage {
	db.Exec(`CREATE TABLE IF NOT EXISTS storage (key VARCHAR(255) PRIMARY KEY, value BYTEA)`)
	fmt.Println("Connected to Postgres")
	return &PostgresStorage{db: db}
}

func (s *PostgresStorage) Store(key string, value []byte) error {
	_, err := s.db.Exec(`INSERT INTO storage (key, value) VALUES ($1, $2) ON CONFLICT (key) DO UPDATE SET value = $2`, key, value)
	fmt.Println("Storing data in Postgres")
	return err
}
func (s *PostgresStorage) Get(key string) ([]byte, error) {
	var value []byte
	err := s.db.QueryRow("SELECT value FROM storage WHERE key = $1", key).Scan(&value)
	fmt.Println("Getting data from Postgres")
	return value, err
}
func (s *PostgresStorage) Delete(key string) error {
	_, err := s.db.Exec("DELETE FROM storage WHERE key = $1", key)
	fmt.Println("Deleting data from Postgres")
	return err
}
