package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"time"

	"github.com/go-redis/redis/v8"
)

type RedisClient struct {
	Redis *redis.Client
}

func NewRedisClient(host string, port int, username, password string, db int) *RedisClient {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", host, port),
		Username: username,
		Password: password,
		DB:       db,
	})

	redisClient := &RedisClient{}
	redisClient.Redis = rdb

	return redisClient
}

func (s *RedisClient) Get(ctx context.Context, key string) ([]byte, error) {
	val, err := s.Redis.Get(ctx, key).Bytes()
	return val, err
}

func (s *RedisClient) GetBool(ctx context.Context, key string) (bool, error) {
	val, err := s.Redis.Get(ctx, key).Bool()
	return val, err
}

func (s *RedisClient) GetFloat(ctx context.Context, key string) (float64, error) {
	val, err := s.Redis.Get(ctx, key).Float64()
	return val, err
}

func (s *RedisClient) GetInt(ctx context.Context, key string) (int64, error) {
	val, err := s.Redis.Get(ctx, key).Int64()
	return val, err
}

func (s *RedisClient) GetString(ctx context.Context, key string) (string, error) {
	val, err := s.Redis.Get(ctx, key).Result()
	return val, err
}

func (s *RedisClient) GetTTL(ctx context.Context, key string) (time.Duration, error) {
	val, err := s.Redis.TTL(ctx, key).Result()
	return val, err
}

func (s *RedisClient) GetObject(
	ctx context.Context,
	key string,
	obj interface{},
) error {
	valBytes, err := s.Redis.Get(ctx, key).Bytes()

	if err == nil {
		err = json.Unmarshal(valBytes, obj)
	}

	return err
}

func (s *RedisClient) Set(
	ctx context.Context,
	key string,
	val interface{},
	expiration time.Duration,
) error {
	var (
		valValueOf = reflect.ValueOf(val)
		valKind    = valValueOf.Kind()
		err        error
	)

	if valKind == reflect.Struct ||
		valKind == reflect.Map ||
		(valKind == reflect.Slice && valValueOf.Len() > 0 && valValueOf.Index(0).Kind() == reflect.Struct) {

		val, err = json.Marshal(val)
		if err != nil {
			return err
		}
	}

	err = s.Redis.Set(ctx, key, val, expiration).Err()
	if err != nil {
		return err
	}

	return err
}

func (s *RedisClient) Increment(ctx context.Context, key string, val int64) error {
	err := s.Redis.Incr(ctx, key).Err()
	return err
}

func (s *RedisClient) Decrement(ctx context.Context, key string, val int64) error {
	err := s.Redis.Decr(ctx, key).Err()
	return err
}

func (s *RedisClient) Delete(ctx context.Context, key string) error {
	err := s.Redis.Del(ctx, key).Err()
	return err
}

func (s *RedisClient) Exists(ctx context.Context, key string) bool {
	if err := s.Redis.Exists(ctx, key).Err(); err != nil {
		return false
	}

	return true
}

// Result:
// >= 0 remaining time
// -1 if the key exists but has no associated expire
// -2 if the key does not exist
func (s *RedisClient) RemainingTime(ctx context.Context, key string) time.Duration {
	remainingTime := s.Redis.TTL(ctx, key).Val()
	return remainingTime
}
