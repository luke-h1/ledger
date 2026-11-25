package ids

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/google/uuid"
)

const addressHashBytes = 20

var namespace = uuid.MustParse("6ba7b811-9dad-11d1-80b4-00c04fd430c8")

func UserAssetAccount(userID, assetID string) uuid.UUID {
	return accountID(userID, assetID, "user")
}

func WalletID(userID, assetID string) uuid.UUID {
	return accountID(userID, assetID, "wallet")
}

func HoldAccount(userID, assetID string) uuid.UUID {
	return accountID(userID, assetID, "hold")
}

func accountID(userID, assetID, kind string) uuid.UUID {
	name := make([]byte, 0, len(userID)+len(assetID)+len(kind)+2)
	name = append(name, userID...)
	name = append(name, ':')
	name = append(name, assetID...)
	name = append(name, ':')
	name = append(name, kind...)
	return uuid.NewSHA1(namespace, name)
}

func DepositAddress(userID, assetID string) string {
	sum := sha256.Sum256([]byte(userID + ":" + assetID))
	return addressPrefix(assetID) + hex.EncodeToString(sum[:addressHashBytes])
}

func ValidAddress(assetID, address string) bool {
	hexPart, ok := strings.CutPrefix(address, addressPrefix(assetID))
	if !ok || assetID == "" || len(hexPart) != 2*addressHashBytes {
		return false
	}
	for _, c := range hexPart {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func addressPrefix(assetID string) string {
	return strings.ToLower(assetID) + "1"
}
