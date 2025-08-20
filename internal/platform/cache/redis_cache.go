package cache

import (
	"context"
	"encoding/json"
	"test123/pkg/user"
	"time"

	"github.com/go-redis/redis/v8"
)

type redisCache struct {
	client     *redis.Client
	expiration time.Duration
}

func NewRedisCache(client *redis.Client, expiration time.Duration) user.Cache {
	return &redisCache{
		client:     client,
		expiration: expiration,
	}
}

func (r *redisCache) Set(key string, value interface{}) error {
	ctx := context.Background()
	marshaled, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, key, marshaled, r.expiration).Err()
}

func (r *redisCache) Get(key string, dest interface{}) error {
	ctx := context.Background()
	val, err := r.client.Get(ctx, key).Bytes()
	if err != nil {
		return err
	}
	return json.Unmarshal(val, dest)
}

func (r *redisCache) Delete(key string) error {
	ctx := context.Background()
	return r.client.Del(ctx, key).Err()
}
