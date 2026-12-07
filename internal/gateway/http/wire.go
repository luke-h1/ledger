package http

import (
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/platform/pagination"
)

type userBody struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	Scope       string `json:"scope"`
}

type sessionBody struct {
	AccessToken string   `json:"access_token"`
	TokenType   string   `json:"token_type"`
	ExpiresIn   int64    `json:"expires_in"`
	User        userBody `json:"user"`
}

type balanceList struct {
	Data []*ledgerv1.Balance `json:"data"`
}

type priceList struct {
	Data []price `json:"data"`
}

type assetsPage struct {
	Data       []*ledgerv1.Asset `json:"data"`
	Pagination pagination.Info   `json:"pagination"`
}

type transferPage struct {
	Data       []*ledgerv1.Transfer `json:"data"`
	Pagination pagination.Info      `json:"pagination"`
}

type entryPage struct {
	Data       []*ledgerv1.JournalEntry `json:"data"`
	Pagination pagination.Info          `json:"pagination"`
}

type depositPage struct {
	Data       []*ledgerv1.Deposit `json:"data"`
	Pagination pagination.Info     `json:"pagination"`
}

type withdrawalList struct {
	Data []*ledgerv1.Withdrawal `json:"data"`
}

type documentList struct {
	Data []*ledgerv1.Document `json:"data"`
}

type eventList struct {
	Data []*ledgerv1.UserEvent `json:"data"`
}

type transferResult struct {
	Transfer *ledgerv1.Transfer `json:"transfer"`
	Replayed bool               `json:"replayed"`
}

type withdrawalResult struct {
	Withdrawal *ledgerv1.Withdrawal `json:"withdrawal"`
	Replayed   bool                 `json:"replayed"`
}

type documentResult struct {
	Document *ledgerv1.Document `json:"document"`
	Replayed bool               `json:"replayed"`
}

type faucetResult struct {
	TxID    string `json:"tx_id"`
	Address string `json:"address"`
}

type totpSetupResult struct {
	Secret        string   `json:"secret"`
	OtpauthURL    string   `json:"otpauth_url"`
	RecoveryCodes []string `json:"recovery_codes"`
}

type totpConfirmResult struct {
	Confirmed bool `json:"confirmed"`
}

type deviceResult struct {
	ID string `json:"id"`
}

type ticketResult struct {
	Ticket    string `json:"ticket"`
	ExpiresIn int64  `json:"expires_in"`
}

type purgeResult struct {
	Purged bool     `json:"purged"`
	Keys   []string `json:"keys"`
}

type transferInput struct {
	AssetID  string `json:"asset_id"`
	Amount   string `json:"amount"`
	ToUserID string `json:"to_user_id"`
}

type mintInput struct {
	UserID  string `json:"user_id"`
	AssetID string `json:"asset_id"`
	Amount  string `json:"amount"`
}

type codeInput struct {
	Code string `json:"code"`
}

type faucetInput struct {
	AssetID string `json:"asset_id"`
	Amount  string `json:"amount"`
}

type withdrawalInput struct {
	AssetID string `json:"asset_id"`
	Amount  string `json:"amount"`
	Address string `json:"dest_address"`
}

type documentInput struct {
	Type   string `json:"type"`
	Period string `json:"period"`
}

type deviceInput struct {
	Platform string `json:"platform"`
	Token    string `json:"token"`
}
