package currency

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/Dopesonic/worker-service/internal/app/entity"
	"github.com/Dopesonic/worker-service/internal/app/repository"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
)

const rateKeyPrefix = "rates:"

type repoRedis struct {
	client   *redis.Client
	cacheTTL time.Duration
}

func NewRepoFromRedis(client *redis.Client, cacheTTL time.Duration) repository.CurrencyRate {
	return &repoRedis{
		client:   client,
		cacheTTL: cacheTTL,
	}
}

func (r *repoRedis) buildKey(from, to string) string {
	return fmt.Sprintf("%s%s:%s", rateKeyPrefix, from, to)
}

func (r *repoRedis) GetRate(ctx context.Context, from, to string) (float64, error) {
	rawRate, err := r.client.Get(ctx, r.buildKey(from, to)).Result()
	if errors.Is(err, redis.Nil) {
		return 0, entity.ErrRateNotFound
	} else if err != nil {
		return 0, err
	}

	rate, err := strconv.ParseFloat(rawRate, 64)
	if err != nil {
		return 0, fmt.Errorf("parse cached rate %q: %w", rawRate, err)
	}

	return rate, nil
}

func (r *repoRedis) SetRate(ctx context.Context, from, to string, rate float64) error {
	rateStr := strconv.FormatFloat(rate, 'f', -1, 64)
	return r.client.Set(ctx, r.buildKey(from, to), rateStr, r.cacheTTL).Err()
}

func (r *repoRedis) SetRates(ctx context.Context, from string, rates map[string]float64) error {
	pipe := r.client.Pipeline()

	for to, rate := range rates {
		rateStr := strconv.FormatFloat(rate, 'f', -1, 64)
		pipe.Set(ctx, r.buildKey(from, to), rateStr, r.cacheTTL)
	}
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("pipeline error: %w", err)
	}

	log.Info().Ctx(ctx).
		Str("from", from).
		Int("count", len(rates)).
		Msg("Курсы валют сохранены в кеш")

	return nil
}
