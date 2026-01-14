package main

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
)

type RedisStorage struct {
	client *redis.Client
}

func NewRedisStorage(client *redis.Client) Storage {
	fmt.Println("Connected to Redis")
	return &RedisStorage{client: client}
}

func (s *RedisStorage) Store(key string, value []byte) error {
	err := s.client.Set(context.Background(), key, value, 0).Err()
	fmt.Println("Storing data in Redis")
	return err
}
func (s *RedisStorage) Get(key string) ([]byte, error) {
	val, err := s.client.Get(context.Background(), key).Bytes()
	fmt.Println("Getting data from Redis")
	return val, err
}
func (s *RedisStorage) Delete(key string) error {
	err := s.client.Del(context.Background(), key).Err()
	fmt.Println("Deleting data from Redis")
	return err
}
