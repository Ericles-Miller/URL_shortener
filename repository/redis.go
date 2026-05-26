package repository

import (
	"context"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
)

type repository struct {
	rdb *redis.Client
}

type IRedis interface {
	GetFullURL(ctx context.Context, code string) (string, error)
	SaveShortenedURL(ctx context.Context, url string) (string, error)
}

func NewRedis(rdb *redis.Client) IRedis {
	return repository{rdb: rdb}
}

func (s repository) SaveShortenedURL(ctx context.Context, _url string) (string, error) {
	var code string

	for range 5 {
		code = genCode()

		if err := s.rdb.HGet(ctx, "shortener", code).Err(); err != nil {
			if errors.Is(err, redis.Nil) {
				break
			}
			return "", fmt.Errorf("failed to get code from shortener: %w", err)
		}
	}

	if err := s.rdb.HSet(ctx, "shortener", code, _url).Err(); err != nil {
		return "", fmt.Errorf("failed to set code in shortener: %w", err)
	}

	return code, nil
}

func (s repository) GetFullURL(ctx context.Context, code string) (string, error) {
	fullUrl, err := s.rdb.HGet(ctx, "shortener", code).Result()
	if err != nil {
		return "", fmt.Errorf("failed to get code from shortener: %w", err)
	}

	return fullUrl, nil
}
