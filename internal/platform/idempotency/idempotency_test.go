package idempotency

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHashSeparatesParts(t *testing.T) {
	require.NotEqual(t, Hash([]byte("ab"), []byte("c")), Hash([]byte("a"), []byte("bc")))
	require.Equal(t, Hash([]byte("POST"), []byte("{}")), Hash([]byte("POST"), []byte("{}")))
}
