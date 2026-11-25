package lockout

import (
	"context"
	"errors"

	"github.com/redis/go-redis/v9"
)

const threshold = 5

var failure = redis.NewScript(`
local n = redis.call('INCR', KEYS[1])
local ttl = 900
if n >= tonumber(ARGV[1]) then
	ttl = 30 * 2 ^ math.min(n - tonumber(ARGV[1]), 6)
end
redis.call('EXPIRE', KEYS[1], ttl)
return n
`)

type Redis struct {
	Client redis.UniversalClient
}

func key(id string) string { return "auth:lockout:" + id }

func (r Redis) IsLocked(ctx context.Context, ids ...string) (bool, error) {
	cmds := make([]*redis.StringCmd, len(ids))
	_, err := r.Client.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		for i, id := range ids {
			cmds[i] = pipe.Get(ctx, key(id))
		}
		return nil
	})
	if err != nil && !errors.Is(err, redis.Nil) {
		return false, err
	}
	for _, cmd := range cmds {
		n, err := cmd.Int()
		if errors.Is(err, redis.Nil) {
			continue
		}
		if err != nil {
			return false, err
		}
		if n >= threshold {
			return true, nil
		}
	}
	return false, nil
}

func (r Redis) Failure(ctx context.Context, ids ...string) error {
	_, err := r.Client.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		for _, id := range ids {
			failure.Eval(ctx, pipe, []string{key(id)}, threshold)
		}
		return nil
	})
	return err
}

func (r Redis) Reset(ctx context.Context, ids ...string) error {
	_, err := r.Client.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		for _, id := range ids {
			pipe.Del(ctx, key(id))
		}
		return nil
	})
	return err
}
