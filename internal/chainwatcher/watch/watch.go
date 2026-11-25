package watch

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/platform/pagination"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var required = map[string]int32{"FAKEBTC": 3, "FAKEETH": 12, "FAKEUSD": 1}

var ErrNotFound = errors.New("deposit not found")

const (
	statusPending    = "pending"
	statusConfirming = "confirming"
	statusSettled    = "settled"
	statusReversed   = "reversed"

	pollInterval   = time.Second
	fullSweepEvery = 30
	insertBatch    = 1000
	updateBatch    = 1000
	reorgWindow    = 100
	leaseTTL       = 10 * time.Second
)

type scanCursor struct {
	AssetID   string `gorm:"primaryKey;column:asset_id"`
	Height    int64
	BlockHash string    `gorm:"column:block_hash"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (scanCursor) TableName() string { return "cursors" }

type Deposit struct {
	ID                    uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID                uuid.UUID `gorm:"type:uuid;column:user_id"`
	AssetID               string    `gorm:"column:asset_id"`
	TxID                  string    `gorm:"column:tx_id"`
	OutputIndex           int32     `gorm:"column:output_index"`
	Address               string
	Amount                decimal.Decimal `gorm:"type:numeric"`
	Status                string
	Confirmations         int32
	RequiredConfirmations int32     `gorm:"column:required_confirmations"`
	LedgerSequence        *int64    `gorm:"column:ledger_sequence"`
	CreatedAt             time.Time `gorm:"column:created_at"`
	UpdatedAt             time.Time `gorm:"column:updated_at"`
}

func (Deposit) TableName() string { return "deposits" }

type chainTx struct {
	AssetID     string `gorm:"primaryKey;column:asset_id"`
	TxID        string `gorm:"primaryKey;column:tx_id"`
	BlockHeight *int64 `gorm:"column:block_height"`
	Raw         []byte
}

func (chainTx) TableName() string { return "transactions" }

type utxo struct {
	AssetID     string `gorm:"column:asset_id"`
	TxID        string `gorm:"column:tx_id"`
	OutputIndex int32  `gorm:"column:output_index"`
	Address     string
	Amount      decimal.Decimal `gorm:"type:numeric"`
	SpentBy     *string         `gorm:"column:spent_by"`
	BlockHeight *int64          `gorm:"column:block_height"`
}

func (utxo) TableName() string { return "utxos" }

type meta struct {
	AssetID   string `gorm:"primaryKey;column:asset_id"`
	TipHeight int64  `gorm:"column:tip_height"`
	TipHash   string `gorm:"column:tip_hash"`
	Model     string
}

func (meta) TableName() string { return "chain_meta" }

type wallet struct {
	UserID  uuid.UUID `gorm:"column:user_id"`
	AssetID string    `gorm:"column:asset_id"`
	Address string
}

func (wallet) TableName() string { return "wallets" }

type output struct {
	TxID        string
	OutputIndex int32
	Address     string
	Amount      decimal.Decimal
}

type step int

const (
	stepNone step = iota
	stepSave
	stepSettle
	stepReverse
)

type Loop struct {
	Watch    *gorm.DB
	Chain    *gorm.DB
	Accounts *gorm.DB
	Ledger   ledgerv1.LedgerServiceClient
	owner    uuid.UUID
}

func (l *Loop) Run(ctx context.Context) {
	l.owner = uuid.New()
	tick := time.NewTicker(pollInterval)
	defer tick.Stop()
	for n := 0; ; n++ {
		select {
		case <-ctx.Done():
			l.releaseLeases(context.WithoutCancel(ctx))
			return
		case <-tick.C:
			if err := l.poll(ctx, n%fullSweepEvery == 0); err != nil {
				slog.Warn("watch", "err", err.Error())
			}
		}
	}
}

func (l *Loop) poll(ctx context.Context, sweep bool) error {
	var tips []meta
	if err := l.Chain.WithContext(ctx).Find(&tips).Error; err != nil {
		return err
	}
	cursors, err := l.cursors(ctx, tips)
	if err != nil {
		return err
	}
	for _, tip := range tips {
		owned, err := l.lease(ctx, tip.AssetID)
		if err != nil {
			return err
		}
		if !owned {
			continue
		}
		if err := l.scan(ctx, tip, cursors[tip.AssetID], sweep); err != nil {
			slog.Warn("watch", "asset", tip.AssetID, "err", err.Error())
		}
	}
	return nil
}

func (l *Loop) lease(ctx context.Context, assetID string) (bool, error) {
	res := l.Watch.WithContext(ctx).Exec(
		"UPDATE cursors SET lease_owner = ?, lease_until = now() + ?::interval WHERE asset_id = ? AND (lease_owner IS NULL OR lease_owner = ? OR lease_until < now())",
		l.owner, leaseTTL.String(), assetID, l.owner,
	)
	return res.RowsAffected == 1, res.Error
}

func (l *Loop) releaseLeases(ctx context.Context) {
	err := l.Watch.WithContext(ctx).Exec("UPDATE cursors SET lease_owner = NULL, lease_until = NULL WHERE lease_owner = ?", l.owner).Error
	if err != nil {
		slog.Warn("watch release leases", "err", err.Error())
	}
}

func (l *Loop) cursors(ctx context.Context, tips []meta) (map[string]scanCursor, error) {
	var rows []scanCursor
	if err := l.Watch.WithContext(ctx).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[string]scanCursor, len(tips))
	for _, row := range rows {
		out[row.AssetID] = row
	}
	var missing []scanCursor
	for _, tip := range tips {
		if _, ok := out[tip.AssetID]; !ok {
			row := scanCursor{AssetID: tip.AssetID, Height: 0, BlockHash: "genesis", UpdatedAt: time.Now().UTC()}
			out[tip.AssetID] = row
			missing = append(missing, row)
		}
	}
	if len(missing) == 0 {
		return out, nil
	}
	return out, l.Watch.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&missing).Error
}

func (l *Loop) scan(ctx context.Context, tip meta, cursor scanCursor, sweep bool) error {
	outs, err := l.outputs(ctx, tip, min(cursor.Height, tip.TipHeight))
	if err != nil {
		return err
	}
	inserted, err := l.record(ctx, tip.AssetID, outs)
	if err != nil {
		return err
	}
	moved := tip.TipHeight != cursor.Height || tip.TipHash != cursor.BlockHash
	if !moved && inserted == 0 && !sweep {
		return nil
	}
	if err := l.confirm(ctx, tip); err != nil {
		return err
	}
	if !moved {
		return nil
	}
	return l.Watch.WithContext(ctx).Model(&scanCursor{}).Where("asset_id = ?", tip.AssetID).
		Updates(map[string]any{"height": tip.TipHeight, "block_hash": tip.TipHash, "updated_at": time.Now().UTC()}).Error
}

func (l *Loop) outputs(ctx context.Context, tip meta, from int64) ([]output, error) {
	q := l.Chain.WithContext(ctx)
	if tip.Model == "utxo" {
		var outs []output
		err := q.Model(&utxo{}).Select("tx_id", "output_index", "address", "amount").
			Where("asset_id = ? AND block_height >= ? AND spent_by IS NULL", tip.AssetID, from).Find(&outs).Error
		return outs, err
	}
	var txs []chainTx
	if err := q.Select("tx_id", "raw").Where("asset_id = ? AND block_height >= ?", tip.AssetID, from).Find(&txs).Error; err != nil {
		return nil, err
	}
	return accountOutputs(txs), nil
}

func accountOutputs(txs []chainTx) []output {
	outs := make([]output, 0, len(txs))
	for _, item := range txs {
		var body struct {
			To          string `json:"to"`
			Amount      string `json:"amount"`
			OutputIndex int32  `json:"output_index"`
		}
		if err := json.Unmarshal(item.Raw, &body); err != nil || body.To == "" {
			continue
		}
		amount, err := decimal.NewFromString(body.Amount)
		if err != nil {
			continue
		}
		outs = append(outs, output{TxID: item.TxID, OutputIndex: body.OutputIndex, Address: body.To, Amount: amount})
	}
	return outs
}

func (l *Loop) record(ctx context.Context, asset string, outs []output) (int64, error) {
	if len(outs) == 0 {
		return 0, nil
	}
	addresses := make([]string, 0, len(outs))
	for _, out := range outs {
		addresses = append(addresses, out.Address)
	}
	var owners []wallet
	if err := l.Accounts.WithContext(ctx).Select("user_id", "address").
		Where("asset_id = ? AND address IN ?", asset, addresses).Find(&owners).Error; err != nil {
		return 0, err
	}
	if len(owners) == 0 {
		return 0, nil
	}
	ownerOf := make(map[string]uuid.UUID, len(owners))
	for _, owner := range owners {
		ownerOf[owner.Address] = owner.UserID
	}
	now := time.Now().UTC()
	rows := make([]Deposit, 0, len(owners))
	for _, out := range outs {
		userID, ok := ownerOf[out.Address]
		if !ok {
			continue
		}
		rows = append(rows, Deposit{
			ID: uuid.New(), UserID: userID, AssetID: asset, TxID: out.TxID, OutputIndex: out.OutputIndex,
			Address: out.Address, Amount: out.Amount, Status: statusPending, RequiredConfirmations: required[asset],
			CreatedAt: now, UpdatedAt: now,
		})
	}
	res := l.Watch.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "asset_id"}, {Name: "tx_id"}, {Name: "output_index"}},
		DoNothing: true,
	}).CreateInBatches(&rows, insertBatch)
	return res.RowsAffected, res.Error
}

func (l *Loop) confirm(ctx context.Context, tip meta) error {
	asset := tip.AssetID
	need := required[asset]
	var rows []Deposit
	if err := l.Watch.WithContext(ctx).
		Where("asset_id = ? AND (status IN ? OR (status = ? AND confirmations < ?))", asset, []string{statusPending, statusConfirming}, statusSettled, need+reorgWindow).
		Find(&rows).Error; err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	ids := make([]string, len(rows))
	for i, row := range rows {
		ids[i] = row.TxID
	}
	var txs []chainTx
	if err := l.Chain.WithContext(ctx).Select("tx_id", "block_height").Where("asset_id = ? AND tx_id IN ?", asset, ids).Find(&txs).Error; err != nil {
		return err
	}
	heights := make(map[string]*int64, len(txs))
	for _, item := range txs {
		heights[item.TxID] = item.BlockHeight
	}
	now := time.Now().UTC()
	var changed []Deposit
	for _, row := range rows {
		height, onChain := heights[row.TxID]
		next, action := plan(row, onChain, height, tip.TipHeight, need)
		var err error
		switch action {
		case stepNone:
			continue
		case stepSettle:
			err = l.settle(ctx, &next)
		case stepReverse:
			err = l.reverse(ctx, next)
		case stepSave:
		}
		if err != nil {
			return errors.Join(err, l.save(ctx, changed))
		}
		next.UpdatedAt = now
		changed = append(changed, next)
	}
	return l.save(ctx, changed)
}

func plan(row Deposit, onChain bool, height *int64, tipHeight int64, need int32) (Deposit, step) {
	switch {
	case !onChain:
		if row.Status != statusSettled {
			return row, stepNone
		}
		row.Status = statusReversed
		return row, stepReverse
	case height == nil:
		return row, stepNone
	}
	conf := int32(max(tipHeight-*height+1, 0))
	action := stepNone
	if conf != row.Confirmations {
		action = stepSave
	}
	row.Confirmations = conf
	switch {
	case row.Status != statusSettled && conf >= need:
		row.Status = statusSettled
		action = stepSettle
	case row.Status == statusPending:
		row.Status = statusConfirming
		action = stepSave
	}
	return row, action
}

func (l *Loop) settle(ctx context.Context, row *Deposit) error {
	res, err := l.Ledger.ApplyDeposit(ctx, &ledgerv1.ApplyDepositRequest{
		UserId: row.UserID.String(), AssetId: row.AssetID, Amount: row.Amount.String(),
		TxId: row.TxID, OutputIndex: row.OutputIndex,
	})
	if err != nil {
		return err
	}
	seq := res.GetTransfer().GetSequence()
	row.LedgerSequence = &seq
	return nil
}

func (l *Loop) reverse(ctx context.Context, row Deposit) error {
	_, err := l.Ledger.ReverseDeposit(ctx, &ledgerv1.ReverseDepositRequest{
		UserId: row.UserID.String(), AssetId: row.AssetID, Amount: row.Amount.String(),
		TxId: row.TxID, OutputIndex: row.OutputIndex,
	})
	return err
}

func (l *Loop) save(ctx context.Context, rows []Deposit) error {
	for len(rows) > 0 {
		chunk := rows[:min(len(rows), updateBatch)]
		rows = rows[len(chunk):]
		query, args := depositUpdate(chunk)
		if err := l.Watch.WithContext(ctx).Exec(query, args...).Error; err != nil {
			return err
		}
	}
	return nil
}

func depositUpdate(rows []Deposit) (string, []any) {
	const row = "(?::uuid, ?::text, ?::int, ?::bigint, ?::timestamptz)"
	var b strings.Builder
	b.Grow(160 + len(rows)*(len(row)+1))
	b.WriteString("UPDATE deposits AS d SET status = v.status, confirmations = v.confirmations, ledger_sequence = v.ledger_sequence, updated_at = v.updated_at FROM (VALUES ")
	args := make([]any, 0, len(rows)*5)
	for i, r := range rows {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(row)
		args = append(args, r.ID, r.Status, r.Confirmations, r.LedgerSequence, r.UpdatedAt)
	}
	b.WriteString(") AS v(id, status, confirmations, ledger_sequence, updated_at) WHERE d.id = v.id")
	return b.String(), args
}

func (l *Loop) List(ctx context.Context, userID uuid.UUID, cursor string, limit int) ([]Deposit, string, bool, error) {
	q := l.Watch.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Order("id DESC").Limit(limit + 1)
	if cursor != "" {
		parts, err := pagination.DecodeKeyset(cursor)
		if err != nil || len(parts) != 2 {
			return nil, "", false, pagination.ErrBadCursor
		}
		tsRaw, okTS := parts[0].(string)
		idRaw, okID := parts[1].(string)
		if !okTS || !okID {
			return nil, "", false, pagination.ErrBadCursor
		}
		ts, err := time.Parse(time.RFC3339Nano, tsRaw)
		if err != nil {
			return nil, "", false, pagination.ErrBadCursor
		}
		id, err := uuid.Parse(idRaw)
		if err != nil {
			return nil, "", false, pagination.ErrBadCursor
		}
		q = q.Where("created_at < ? OR (created_at = ? AND id < ?)", ts, ts, id)
	}
	var rows []Deposit
	if err := q.Find(&rows).Error; err != nil {
		return nil, "", false, err
	}
	if len(rows) <= limit {
		return rows, "", false, nil
	}
	rows = rows[:limit]
	last := rows[limit-1]
	next, err := pagination.EncodeKeyset(last.CreatedAt.UTC().Format(time.RFC3339Nano), last.ID.String())
	if err != nil {
		return nil, "", false, err
	}
	return rows, next, true, nil
}

func (l *Loop) Get(ctx context.Context, id uuid.UUID) (Deposit, error) {
	var row Deposit
	err := l.Watch.WithContext(ctx).Take(&row, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Deposit{}, ErrNotFound
	}
	return row, err
}
