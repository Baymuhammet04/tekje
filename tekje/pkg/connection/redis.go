package connection 

import (
	"context"
	"fmt"
	"time"

	"github.com/Baymuhammet04/tekje/internal/config"
	"github.com/redis/go-redis/v9"
)

var _ Cache = (*Redis)(nil)

type Redis struct {
 redis *redis.Client
}

func NewCache(ctx context.Context, cfgs config.RedisConfig) (*Redis, error) {
 dsn := cfgs.GenerateDSN()
 options := &redis.Options{
  Addr:     dsn,
  Password: cfgs.Password,
  DB:       0,
 }
 rdb := redis.NewClient(options)
 if err := rdb.Ping(ctx).Err(); err != nil {
  return nil, fmt.Errorf("rdb.Ping: %w", err)
 }

 return &Redis{redis: rdb}, nil
}

type Cache interface {
 Set(ctx context.Context, key string, value string, expiration time.Duration) error
 Get(ctx context.Context, key string) (string, error)
 Del(ctx context.Context, key ...string) error
 Expire(ctx context.Context, key string, expiration time.Duration) error
 SAdd(ctx context.Context, key string, members interface{}) error
 SRem(ctx context.Context, key string, members interface{}) error
 SMembers(ctx context.Context, key string) ([]string, error)
 Subscribe(ctx context.Context, channels ...string) *redis.PubSub
 Close() error
}

func (r *Redis) Set(ctx context.Context, key string, value string, expiration time.Duration) error {
 return r.redis.Set(ctx, key, value, expiration).Err()
}

func (r *Redis) Get(ctx context.Context, key string) (string, error) {
 return r.redis.Get(ctx, key).Result()
}

func (r *Redis) Del(ctx context.Context, key ...string) error {
 return r.redis.Del(ctx, key...).Err()
}

func (r *Redis) Expire(ctx context.Context, key string, expiration time.Duration) error {
 return r.redis.Expire(ctx, key, expiration).Err()
}

func (r *Redis) SAdd(ctx context.Context, key string, members interface{}) error {
 return r.redis.SAdd(ctx, key, members).Err()
}

func (r *Redis) SRem(ctx context.Context, key string, members interface{}) error {
 return r.redis.SRem(ctx, key, members).Err()
}

func (r *Redis) SMembers(ctx context.Context, key string) ([]string, error) {
 return r.redis.SMembers(ctx, key).Result()
}

func (r *Redis) Close() error {
 return r.redis.Close()
}

func (r *Redis) Subscribe(ctx context.Context, channels ...string) *redis.PubSub {
 return r.redis.Subscribe(ctx, channels...)
}