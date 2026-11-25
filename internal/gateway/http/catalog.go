package http

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/platform/cache"
	"github.com/luke-h1/ledger/internal/platform/pagination"
)

const (
	keyPrices      = "price:all"
	priceFreshFor  = 10 * time.Second
	priceStaleFor  = 30 * time.Second
	priceMaxAgeHdr = "public, max-age=10"
)

func keyPrice(assetID string) string {
	return "price:" + assetID
}

type price struct {
	AssetID string `json:"asset_id"`
	Quote   string `json:"quote"`
	Price   string `json:"price"`
	AsOf    string `json:"as_of"`
}

func toPrice(row *ledgerv1.Price) price {
	return price{AssetID: row.GetAssetId(), Quote: row.GetQuote(), Price: row.GetPrice(), AsOf: row.GetAsOf()}
}

func (s *Server) prices(ctx context.Context) ([]price, error) {
	return cache.ServeStale(ctx, s.Catalog, &s.priceFills, keyPrices, priceFreshFor, priceStaleFor, func(ctx context.Context) ([]price, error) {
		res, err := s.Prices.ListPrices(ctx, &ledgerv1.ListPricesRequest{})
		if err != nil {
			return nil, err
		}
		out := make([]price, 0, len(res.GetPrices()))
		for _, row := range res.GetPrices() {
			out = append(out, toPrice(row))
		}
		return out, nil
	})
}

func (s *Server) price(ctx context.Context, assetID string) (price, error) {
	return cache.ServeStale(ctx, s.Catalog, &s.priceFills, keyPrice(assetID), priceFreshFor, priceStaleFor, func(ctx context.Context) (price, error) {
		res, err := s.Prices.GetPrice(ctx, &ledgerv1.GetPriceRequest{AssetId: assetID})
		return toPrice(res.GetPrice()), err
	})
}

func (s *Server) listPrices(w http.ResponseWriter, r *http.Request) {
	rows, err := s.prices(r.Context())
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", priceMaxAgeHdr)
	writeJSON(w, http.StatusOK, map[string]any{"data": items(rows)})
}

func (s *Server) getPrice(w http.ResponseWriter, r *http.Request) {
	row, err := s.price(r.Context(), chi.URLParam(r, "asset"))
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", priceMaxAgeHdr)
	writeJSON(w, http.StatusOK, row)
}

func (s *Server) listAssets(w http.ResponseWriter, r *http.Request) {
	page, limit, err := pagination.ParsePage(r.URL.Query())
	if err != nil {
		s.problem(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := s.Ledger.ListAssets(r.Context(), &ledgerv1.ListAssetsRequest{Page: int32(page), Limit: int32(limit)})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data":       items(res.GetAssets()),
		"pagination": pagination.PageInfo(page, limit, res.GetTotalCount()),
	})
}

func (s *Server) listTransfers(w http.ResponseWriter, r *http.Request) {
	cursor, limit, err := pagination.ParseCursor(r.URL.Query())
	if err != nil {
		s.problem(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := s.Ledger.ListTransfers(r.Context(), &ledgerv1.ListTransfersRequest{UserId: userID(r), Cursor: cursor, Limit: int32(limit)})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data":       items(res.GetTransfers()),
		"pagination": pagination.CursorInfo(limit, res.GetNextCursor(), res.GetHasMore()),
	})
}
