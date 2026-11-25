package claims

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSteppedUpExpiresAfterFiveMinutes(t *testing.T) {
	at := time.Unix(1_800_000_000, 0)
	c := &Claims{StepUpAt: at.Unix()}
	require.True(t, c.SteppedUp(at.Add(299*time.Second)))
	require.False(t, c.SteppedUp(at.Add(300*time.Second)))
	require.False(t, (&Claims{}).SteppedUp(at))
}
