package cache

const (
	KeyJWKS   = "auth:jwks"
	KeyPrices = "price:all"
)

func KeyPrice(assetID string) string {
	return "price:" + assetID
}
