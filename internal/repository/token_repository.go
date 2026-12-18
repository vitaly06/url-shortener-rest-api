package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

var ErrRefreshTokenNotFound = errors.New("refresh token not found")

type TokenRepository struct {
	rdb *redis.Client
}

func NewTokenRepository(rdb *redis.Client) *TokenRepository {
	return &TokenRepository{
		rdb: rdb,
	}
}

func (r *TokenRepository) key(token string) string {
	return "refresh:" + token
}

func (r *TokenRepository) Save(ctx context.Context, token string, userID uuid.UUID, ttl time.Duration) error {
	return r.rdb.Set(ctx, r.key(token), userID.String(), ttl).Err()
}

func (r *TokenRepository) GetUserID(ctx context.Context, token string) (uuid.UUID, error) {
	val, err := r.rdb.Get(ctx, r.key(token)).Result()
	if errors.Is(err, redis.Nil) {
		return uuid.Nil, ErrRefreshTokenNotFound
	}
	if err != nil {
		return uuid.Nil, err
	}
	return uuid.Parse(val)
}

func (r *TokenRepository) Delete(ctx context.Context, token string) error {
	return r.rdb.Del(ctx, r.key(token)).Err()
}
