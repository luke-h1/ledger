package ids

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/google/uuid"
)

var namespace = uuid.MustParse("6ba7b811-9dad-11d1-80b4-00c04fd430c8")

func UserAssetAccount(userID, assetID string) uuid.UUID {
	return uuid.NewSHA1(namespace, []byte(userID+":"+assetID+":user"))
}

func WalletID(userID, assetID string) uuid.UUID {
	return uuid.NewSHA1(namespace, []byte(userID+":"+assetID+":wallet"))
}

func HoldAccount(userID, assetID string) uuid.UUID {
	return uuid.NewSHA1(namespace, []byte(userID+":"+assetID+":hold"))
}

func DepositAddress(assetID, userID string) string {
	sum := sha256.Sum256([]byte(userID + ":" + assetID))
	return strings.ToLower(assetID) + "1" + hex.EncodeToString(sum[:20])
}
