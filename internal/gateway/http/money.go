package http

import (
	"net/http"
	"strconv"
	"time"

	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/platform/ids"
	"github.com/luke-h1/ledger/internal/platform/pagination"
)

func (s *Server) createTransfer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AssetID  string `json:"asset_id"`
		Amount   string `json:"amount"`
		ToUserID string `json:"to_user_id"`
	}
	cmd, ok := s.readCommand(w, r, &req)
	if !ok {
		return
	}
	res, err := s.Ledger.Transfer(r.Context(), &ledgerv1.TransferRequest{
		FromUserId: userID(r), ToUserId: req.ToUserID, AssetId: req.AssetID,
		Amount: req.Amount, IdempotencyKey: cmd.key, RequestHash: cmd.hash,
	})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	writeTransfer(w, res.GetTransfer(), res.GetReplayed())
}

func (s *Server) adminMint(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID  string `json:"user_id"`
		AssetID string `json:"asset_id"`
		Amount  string `json:"amount"`
	}
	cmd, ok := s.readCommand(w, r, &req)
	if !ok {
		return
	}
	res, err := s.Ledger.Mint(r.Context(), &ledgerv1.MintRequest{
		UserId: req.UserID, AssetId: req.AssetID, Amount: req.Amount, IdempotencyKey: cmd.key, RequestHash: cmd.hash,
	})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	writeTransfer(w, res.GetTransfer(), res.GetReplayed())
}

func writeTransfer(w http.ResponseWriter, transfer *ledgerv1.Transfer, replayed bool) {
	w.Header().Set(headerSequence, strconv.FormatInt(transfer.GetSequence(), 10))
	writeJSON(w, http.StatusCreated, map[string]any{"transfer": transfer, "replayed": replayed})
}

func (s *Server) listBalances(w http.ResponseWriter, r *http.Request) {
	res, err := s.Ledger.BatchGetBalances(r.Context(), &ledgerv1.BatchGetBalancesRequest{
		Queries: []*ledgerv1.GetBalanceRequest{{UserId: userID(r), MinSequence: minSequence(r)}},
	})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items(res.GetBalances())})
}

func (s *Server) listEntries(w http.ResponseWriter, r *http.Request) {
	cursor, limit, err := pagination.ParseCursor(r.URL.Query())
	if err != nil {
		s.problem(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := s.Ledger.ListEntries(r.Context(), &ledgerv1.ListEntriesRequest{
		UserId: userID(r), AssetId: r.URL.Query().Get("asset_id"), Cursor: cursor, Limit: int32(limit),
		MinSequence: minSequence(r),
	})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data":       items(res.GetEntries()),
		"pagination": pagination.CursorInfo(limit, res.GetNextCursor(), res.GetHasMore()),
	})
}

func (s *Server) stepUp(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code string `json:"code"`
	}
	if !s.decode(w, r, &body) {
		return
	}
	c := claimsFrom(r.Context())
	res, err := s.Auth.VerifyStepUp(r.Context(), &ledgerv1.VerifyStepUpRequest{UserId: c.Subject, SessionId: c.SID, Code: body.Code})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	s.writeSession(w, http.StatusOK, res.GetToken())
}

func (s *Server) setupTOTP(w http.ResponseWriter, r *http.Request) {
	res, err := s.Auth.SetupTOTP(r.Context(), &ledgerv1.SetupTOTPRequest{UserId: userID(r)})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"secret": res.GetSecret(), "otpauth_url": res.GetOtpauthUrl(), "recovery_codes": res.GetRecoveryCodes()})
}

func (s *Server) confirmTOTP(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code string `json:"code"`
	}
	if !s.decode(w, r, &body) {
		return
	}
	res, err := s.Auth.ConfirmTOTP(r.Context(), &ledgerv1.ConfirmTOTPRequest{UserId: userID(r), Code: body.Code})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"confirmed": res.GetConfirmed()})
}

func (s *Server) faucet(w http.ResponseWriter, r *http.Request) {
	var body struct {
		AssetID string `json:"asset_id"`
		Amount  string `json:"amount"`
	}
	if !s.decode(w, r, &body) {
		return
	}
	wallet, err := s.Accounts.GetDepositAddress(r.Context(), &ledgerv1.GetDepositAddressRequest{UserId: userID(r), AssetId: body.AssetID})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	address := wallet.GetWallet().GetAddress()
	res, err := s.Chain.Faucet(r.Context(), &ledgerv1.FaucetRequest{AssetId: body.AssetID, ToAddress: address, Amount: body.Amount})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"tx_id": res.GetTxId(), "address": address})
}

func (s *Server) listDeposits(w http.ResponseWriter, r *http.Request) {
	cursor, limit, err := pagination.ParseCursor(r.URL.Query())
	if err != nil {
		s.problem(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := s.Watcher.ListDeposits(r.Context(), &ledgerv1.ListDepositsRequest{UserId: userID(r), Cursor: cursor, Limit: int32(limit)})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items(res.GetDeposits()), "pagination": pagination.CursorInfo(limit, res.GetNextCursor(), res.GetHasMore())})
}

func (s *Server) createWithdrawal(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AssetID string `json:"asset_id"`
		Amount  string `json:"amount"`
		Address string `json:"dest_address"`
	}
	cmd, ok := s.readCommand(w, r, &req)
	if !ok {
		return
	}
	if !ids.ValidAddress(req.AssetID, req.Address) {
		s.problem(w, http.StatusBadRequest, "dest_address is not a valid address for "+req.AssetID)
		return
	}
	c := claimsFrom(r.Context())
	res, err := s.Withdrawals.CreateWithdrawal(r.Context(), &ledgerv1.CreateWithdrawalRequest{
		UserId: c.Subject, AssetId: req.AssetID, Amount: req.Amount, DestAddress: req.Address,
		IdempotencyKey: cmd.key, RequestHash: cmd.hash, StepUpOk: c.SteppedUp(time.Now()),
	})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"withdrawal": res.GetWithdrawal(), "replayed": res.GetReplayed()})
}

func (s *Server) listWithdrawals(w http.ResponseWriter, r *http.Request) {
	_, limit, err := pagination.ParseCursor(r.URL.Query())
	if err != nil {
		s.problem(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := s.Withdrawals.ListWithdrawals(r.Context(), &ledgerv1.ListWithdrawalsRequest{UserId: userID(r), Limit: int32(limit)})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items(res.GetWithdrawals())})
}

func (s *Server) createDocument(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Type   string `json:"type"`
		Period string `json:"period"`
	}
	cmd, ok := s.readCommand(w, r, &body)
	if !ok {
		return
	}
	res, err := s.Documents.CreateDocument(r.Context(), &ledgerv1.CreateDocumentRequest{
		UserId: userID(r), Type: body.Type, Period: body.Period, IdempotencyKey: cmd.key,
	})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"document": res.GetDocument(), "replayed": res.GetReplayed()})
}

func (s *Server) listDocuments(w http.ResponseWriter, r *http.Request) {
	_, limit, err := pagination.ParseCursor(r.URL.Query())
	if err != nil {
		s.problem(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := s.Documents.ListDocuments(r.Context(), &ledgerv1.ListDocumentsRequest{UserId: userID(r), Limit: int32(limit)})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items(res.GetDocuments())})
}

func (s *Server) registerDevice(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Platform string `json:"platform"`
		Token    string `json:"token"`
	}
	if !s.decode(w, r, &body) {
		return
	}
	res, err := s.Notifier.RegisterDevice(r.Context(), &ledgerv1.RegisterDeviceRequest{UserId: userID(r), Platform: body.Platform, Token: body.Token})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": res.GetId()})
}

func minSequence(r *http.Request) int64 {
	seq, err := strconv.ParseInt(r.Header.Get(headerMinSequence), 10, 64)
	if err != nil || seq < 0 {
		return 0
	}
	return seq
}
