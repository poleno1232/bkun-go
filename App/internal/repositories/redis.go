package repositories

import (
	"App/internal/config"
	"App/internal/http/local_err"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisRepository struct {
	rdb *redis.Client
}

func NewRedisRepository(cfg *config.AppConfig) *RedisRepository {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Host + ":" + cfg.Redis.Port,
		Password: cfg.Redis.Password,
		Username: cfg.Redis.Username,
		DB:       0,
	})
	return &RedisRepository{rdb: rdb}
}

func (r *RedisRepository) SaveRefreshToken(ctx context.Context, userID uint, tokenHash string, ttl time.Duration) error {
	sessionsKey := "user_sessions:" + strconv.FormatUint(uint64(userID), 10)
	tokenKey := "refresh:" + tokenHash

	pipe := r.rdb.TxPipeline()
	pipe.Set(ctx, tokenKey, userID, ttl)
	pipe.SAdd(ctx, sessionsKey, tokenHash)
	pipe.Expire(ctx, sessionsKey, ttl)

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("exec redis pipeline: %w", err)
	}

	return nil
}

func (r *RedisRepository) InvalidateRefreshToken(ctx context.Context, userID uint, tokenHash string) error {
	sessionsKey := "user_sessions:" + strconv.FormatUint(uint64(userID), 10)
	tokenKey := "refresh:" + tokenHash

	ownerID, err := r.rdb.Get(ctx, tokenKey).Uint64()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return local_err.ErrNotFound
		}
		return fmt.Errorf("get refresh token owner: %w", err)
	}

	if uint(ownerID) != userID {
		return local_err.ErrNotFound
	}

	pipe := r.rdb.TxPipeline()
	pipe.Del(ctx, tokenKey)
	pipe.SRem(ctx, sessionsKey, tokenHash)

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("exec redis pipeline: %w", err)
	}

	return nil
}

func (r *RedisRepository) ConsumeRefreshToken(ctx context.Context, tokenHash string) (uint, error) {
	tokenKey := "refresh:" + tokenHash

	val, err := r.rdb.GetDel(ctx, tokenKey).Uint64()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, local_err.ErrUnauthorized
		}
		return 0, fmt.Errorf("consume refresh token: %w", err)
	}

	userID := uint(val)
	sessionsKey := "user_sessions:" + strconv.FormatUint(val, 10)

	if err := r.rdb.SRem(ctx, sessionsKey, tokenHash).Err(); err != nil {
		slog.Warn("failed to remove consumed token from user sessions", "error", err, "userID", userID)
	}

	return userID, nil
}
