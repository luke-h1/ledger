package ids

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDepositAddressIsAValidAddressForItsAsset(t *testing.T) {
	addr := DepositAddress("9b2f1c3e-0000-4000-8000-000000000001", "FAKEUSD")
	require.True(t, ValidAddress("FAKEUSD", addr), addr)
	require.False(t, ValidAddress("FAKEBTC", addr))
}

func TestValidAddressRejectsMalformed(t *testing.T) {
	for _, addr := range []string{
		"nope",
		"fakeusd1",
		"fakeusd1" + "00112233445566778899aabbccddeeff0011223",
		"fakeusd1" + "00112233445566778899AABBCCDDEEFF00112233",
	} {
		require.False(t, ValidAddress("FAKEUSD", addr), addr)
	}
	require.True(t, ValidAddress("FAKEUSD", "fakeusd1"+"00112233445566778899aabbccddeeff00112233"))
}
