package lockout

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

const threshold = 5

type Redis struct {
	Client redis.UniversalClient
}

func (r Redis) IsLocked(ctx context.Context, id string) (bool, error) {
	n, err := r.Client.Get(ctx, "auth:lockout:"+id).Int()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return n >= threshold, nil
}

func (r Redis) Failure(ctx context.Context, id string) error {
	key := "auth:lockout:" + id
	n, err := r.Client.Incr(ctx, key).Result()
	if err != nil {
		return err
	}
	ttl := 15 * time.Minute
	if n >= threshold {
		shift := min(n-threshold, 6)
		ttl = 30 * time.Second * time.Duration(1<<shift)
	}
	return r.Client.Expire(ctx, key, ttl).Err()
}

func (r Redis) Reset(ctx context.Context, id string) error {
	return r.Client.Del(ctx, "auth:lockout:"+id).Err()
}
