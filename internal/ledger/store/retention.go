package store

import (
	"context"
)

const retentionBatch = 5000

const purgeIdempotencySQL = `DELETE FROM idempotency_keys
WHERE key IN (SELECT key FROM idempotency_keys WHERE expires_at < now() LIMIT ?)`

func (g *Gorm) PurgeExpiredKeys(ctx context.Context) (int64, error) {
	res := g.db.WithContext(ctx).Exec(purgeIdempotencySQL, retentionBatch)
	return res.RowsAffected, res.Error
}
