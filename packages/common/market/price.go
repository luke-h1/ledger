package market

type Price struct {
	AssetID string `json:"asset_id"`
	Quote   string `json:"quote"`
	Price   string `json:"price"`
	AsOf    string `json:"as_of"`
}
