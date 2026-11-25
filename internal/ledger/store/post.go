package store

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/ledger/model"
	"github.com/luke-h1/ledger/internal/platform/db"
	"github.com/luke-h1/ledger/internal/platform/events"
	"github.com/luke-h1/ledger/internal/platform/idempotency"
	"github.com/luke-h1/ledger/internal/platform/ids"
	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrBadAmount    = errors.New("amount must be positive")
	ErrInsufficient = errors.New("insufficient funds")
	ErrSupplyCap    = errors.New("supply cap exceeded")
	ErrSameAccount  = errors.New("cannot move funds to the same account")
	ErrHoldClosed   = errors.New("hold is already closed")
)

type Move struct {
	UserID         *uuid.UUID
	From           uuid.UUID
	To             uuid.UUID
	AssetID        string
	Amount         decimal.Decimal
	Kind           string
	KeyScope       string
	IdempotencyKey string
	RequestHash    string
	PositiveParty  *uuid.UUID
	NegativeParty  *uuid.UUID
	TouchSupply    bool
	System         uuid.UUID
}

func (g *Gorm) Mint(ctx context.Context, userID uuid.UUID, assetID string, amount decimal.Decimal, key, hash string) (model.Transfer, bool, error) {
	issuer, err := g.systemAccount(g.db.WithContext(ctx), assetID, "issuer")
	if err != nil {
		return model.Transfer{}, false, err
	}
	return g.post(ctx, Move{
		UserID: &userID, From: issuer, To: userAccountID(userID, assetID), AssetID: assetID, Amount: amount,
		Kind: "mint", KeyScope: userID.String(), IdempotencyKey: key, RequestHash: hash,
		NegativeParty: &userID, TouchSupply: true, System: issuer,
	})
}

func (g *Gorm) Transfer(ctx context.Context, fromUser, toUser uuid.UUID, assetID string, amount decimal.Decimal, key, hash string) (model.Transfer, bool, error) {
	return g.post(ctx, Move{
		UserID: &fromUser, From: userAccountID(fromUser, assetID), To: userAccountID(toUser, assetID),
		AssetID: assetID, Amount: amount,
		Kind: "transfer", KeyScope: fromUser.String(), IdempotencyKey: key, RequestHash: hash,
		PositiveParty: &fromUser, NegativeParty: &toUser,
	})
}

type DepositRef struct {
	UserID      uuid.UUID
	AssetID     string
	TxID        string
	OutputIndex int32
	Amount      decimal.Decimal
}

func (r DepositRef) key() string {
	return r.AssetID + ":" + r.TxID + ":" + strconv.FormatInt(int64(r.OutputIndex), 10)
}

func (r DepositRef) hash() string {
	return idempotency.Hash([]byte(r.UserID.String()), []byte(r.Amount.String()))
}

func (g *Gorm) Deposit(ctx context.Context, ref DepositRef) (model.Transfer, bool, error) {
	return g.external(ctx, ref, "deposit", true)
}

func (g *Gorm) ReverseDeposit(ctx context.Context, ref DepositRef) (model.Transfer, bool, error) {
	return g.external(ctx, ref, "reversal", false)
}

func (g *Gorm) external(ctx context.Context, ref DepositRef, kind string, inbound bool) (model.Transfer, bool, error) {
	external, err := g.systemAccount(g.db.WithContext(ctx), ref.AssetID, "external")
	if err != nil {
		return model.Transfer{}, false, err
	}
	user := userAccountID(ref.UserID, ref.AssetID)
	from, to := external, user
	pos, neg := (*uuid.UUID)(nil), &ref.UserID
	if !inbound {
		from, to = user, external
		pos, neg = &ref.UserID, nil
	}
	return g.post(ctx, Move{
		UserID: &ref.UserID, From: from, To: to, AssetID: ref.AssetID, Amount: ref.Amount,
		Kind: kind, IdempotencyKey: ref.key(), RequestHash: ref.hash(),
		PositiveParty: pos, NegativeParty: neg, System: external,
	})
}

func (g *Gorm) post(ctx context.Context, m Move) (model.Transfer, bool, error) {
	var transfer model.Transfer
	var replayed bool
	err := g.idempotentTx(ctx, m.IdempotencyKey, func(tx *gorm.DB) error {
		var err error
		transfer, replayed, err = move(tx, m)
		return err
	})
	return transfer, replayed, constraintErr(err)
}

func (g *Gorm) idempotentTx(ctx context.Context, key string, fn func(*gorm.DB) error) error {
	err := g.db.WithContext(ctx).Transaction(fn)
	if key != "" && db.IsUniqueViolation(err) {
		err = g.db.WithContext(ctx).Transaction(fn)
	}
	return err
}

func move(tx *gorm.DB, m Move) (model.Transfer, bool, error) {
	if !m.Amount.IsPositive() {
		return model.Transfer{}, false, ErrBadAmount
	}
	if m.From == m.To {
		return model.Transfer{}, false, ErrSameAccount
	}
	if m.IdempotencyKey != "" {
		existing, found, err := replay(tx, m.scopedKey(), m.RequestHash)
		if err != nil || found {
			return existing, found, err
		}
	}
	tracked := m.trackedAccounts()
	seq, err := lockAndSequence(tx, m.AssetID, tracked)
	if err != nil {
		return model.Transfer{}, false, err
	}
	if m.TouchSupply {
		if err := consumeSupply(tx, m.AssetID, m.Amount); err != nil {
			return model.Transfer{}, false, err
		}
	}
	transfer := model.Transfer{
		ID: uuid.New(), UserID: m.UserID, FromAccount: m.From, ToAccount: m.To,
		AssetID: m.AssetID, Amount: m.Amount, Kind: m.Kind, Sequence: seq, CreatedAt: time.Now().UTC(),
	}
	if m.IdempotencyKey != "" {
		transfer.IdempotencyKey = &m.IdempotencyKey
	}
	return transfer, false, record(tx, m, transfer, tracked)
}

func (m Move) scopedKey() string {
	return m.KeyScope + ":" + m.Kind + ":" + m.IdempotencyKey
}

func (m Move) trackedAccounts() []uuid.UUID {
	out := make([]uuid.UUID, 0, 2)
	for _, id := range []uuid.UUID{m.From, m.To} {
		if id != m.System {
			out = append(out, id)
		}
	}
	return out
}

const lockSQL = `WITH locked AS (
	SELECT account_id FROM balances
	WHERE asset_id = @asset AND account_id IN @accounts
	ORDER BY account_id
	FOR UPDATE
)
SELECT count(*) AS locked, nextval('transfer_sequence') AS sequence FROM locked`

func lockAndSequence(tx *gorm.DB, assetID string, accounts []uuid.UUID) (int64, error) {
	var row struct {
		Locked   int
		Sequence int64
	}
	err := tx.Raw(lockSQL, map[string]any{"asset": assetID, "accounts": accounts}).Scan(&row).Error
	if err != nil {
		return 0, err
	}
	if row.Locked != len(accounts) {
		return 0, ErrNotFound
	}
	return row.Sequence, nil
}

func consumeSupply(tx *gorm.DB, assetID string, amount decimal.Decimal) error {
	res := tx.Model(&model.Asset{}).
		Where("id = ? AND (supply_cap IS NULL OR minted_total + ?::numeric <= supply_cap)", assetID, amount).
		Update("minted_total", gorm.Expr("minted_total + ?::numeric", amount))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrSupplyCap
	}
	return nil
}

const recordSQL = `WITH t AS (
	INSERT INTO transfers (id, user_id, from_account, to_account, asset_id, amount, kind, sequence, idempotency_key, created_at)
	VALUES (@id, @user, @from, @to, @asset, CAST(@amount AS numeric), @kind, @seq, @key, @at)
), j AS (
	INSERT INTO journal_entries (id, sequence, transfer_id, account_id, asset_id, amount, counterparty_user_id, created_at)
	VALUES
		(@credit_id, @seq, @id, @to, @asset, CAST(@amount AS numeric), @positive, @at),
		(@debit_id, @seq, @id, @from, @asset, -(CAST(@amount AS numeric)), @negative, @at)
), o AS (
	INSERT INTO outbox (id, topic, message_key, payload, created_at)
	VALUES (@outbox_id, @topic, @id_text, CAST(@envelope AS jsonb), @at)
), i AS (
	INSERT INTO idempotency_keys (key, user_id, method, path, request_hash, response, status_code, expires_at, created_at)
	SELECT @idem_key, @user, @method, @path, @hash, CAST(@body AS jsonb), 200, @expires, @at
	WHERE CAST(@key AS text) IS NOT NULL
), b AS (
	UPDATE balances
	SET amount = amount + CASE WHEN account_id = @to THEN CAST(@amount AS numeric) ELSE -(CAST(@amount AS numeric)) END, sequence = @seq
	WHERE asset_id = @asset AND account_id IN @tracked
	RETURNING 1
)
SELECT count(*) FROM b`

func record(tx *gorm.DB, m Move, transfer model.Transfer, tracked []uuid.UUID) error {
	body, envelope, err := transferPayloads(transfer)
	if err != nil {
		return err
	}
	var updated int
	err = tx.Raw(recordSQL, map[string]any{
		"id": transfer.ID, "id_text": transfer.ID.String(), "user": m.UserID, "from": m.From, "to": m.To,
		"asset": m.AssetID, "amount": m.Amount.String(), "kind": m.Kind, "seq": transfer.Sequence,
		"key": transfer.IdempotencyKey, "idem_key": m.scopedKey(), "at": transfer.CreatedAt,
		"credit_id": uuid.New(), "debit_id": uuid.New(), "positive": m.PositiveParty, "negative": m.NegativeParty,
		"outbox_id": uuid.New(), "topic": events.Topic, "envelope": string(envelope),
		"method": m.Kind, "path": "/ledger/" + m.Kind, "hash": m.RequestHash, "body": string(body),
		"expires": transfer.CreatedAt.Add(idempotencyTTL), "tracked": tracked,
	}).Scan(&updated).Error
	if err != nil {
		return err
	}
	if updated != len(tracked) {
		return ErrNotFound
	}
	return nil
}

func userAccountID(userID uuid.UUID, assetID string) uuid.UUID {
	return ids.UserAssetAccount(userID.String(), assetID)
}

func (g *Gorm) systemAccount(db *gorm.DB, assetID, kind string) (uuid.UUID, error) {
	cacheKey := assetID + "|" + kind
	if id, ok := g.system.Load(cacheKey); ok {
		return id.(uuid.UUID), nil
	}
	var acct model.Account
	err := db.Select("id").Where("asset_id = ? AND kind = ? AND user_id IS NULL", assetID, kind).Take(&acct).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return uuid.Nil, ErrNotFound
	}
	if err != nil {
		return uuid.Nil, err
	}
	g.system.Store(cacheKey, acct.ID)
	return acct.ID, nil
}

func transferPayloads(transfer model.Transfer) (body, envelope []byte, err error) {
	body, err = json.Marshal(transfer)
	if err != nil {
		return nil, nil, err
	}
	id := transfer.ID.String()
	event := &ledgerv1.EventEnvelope{
		EventId: id, AggregateId: id, AggregateVersion: transfer.Sequence,
		OccurredAt:  transfer.CreatedAt.Format(time.RFC3339Nano),
		PayloadJson: string(body), Type: "ledger." + transfer.Kind,
	}
	if transfer.UserID != nil {
		event.UserId = transfer.UserID.String()
	}
	envelope, err = events.Encode(event)
	return body, envelope, err
}

const idempotencyTTL = 24 * time.Hour

type idemRow struct {
	Key         string         `gorm:"primaryKey"`
	RequestHash string         `gorm:"column:request_hash"`
	Response    datatypes.JSON `gorm:"type:jsonb"`
	ExpiresAt   time.Time      `gorm:"column:expires_at"`
}

func (idemRow) TableName() string { return "idempotency_keys" }

func replay(tx *gorm.DB, key, hash string) (model.Transfer, bool, error) {
	var row idemRow
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Select("request_hash", "response", "expires_at").
		Take(&row, "key = ?", key).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Transfer{}, false, nil
	}
	if err != nil {
		return model.Transfer{}, false, err
	}
	if time.Now().After(row.ExpiresAt) {
		return model.Transfer{}, false, tx.Delete(&idemRow{}, "key = ?", key).Error
	}
	if row.RequestHash != hash {
		return model.Transfer{}, false, idempotency.ErrHashMismatch
	}
	var transfer model.Transfer
	if err := json.Unmarshal(row.Response, &transfer); err != nil {
		return model.Transfer{}, false, err
	}
	return transfer, true, nil
}

func constraintErr(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}
	switch pgErr.Code {
	case "23514":
		return ErrInsufficient
	case "23503":
		return ErrNotFound
	default:
		return err
	}
}
