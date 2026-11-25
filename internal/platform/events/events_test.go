package events

import (
	"testing"

	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"

	"github.com/stretchr/testify/require"
)

func TestDecodeReadsEnvelopeWrittenBeforeProtoEncoding(t *testing.T) {
	raw := []byte(`{"type":"ledger.deposit","user_id":"u1","event_id":"e1","occurred_at":"2026-11-25T18:27:29Z",` +
		`"aggregate_id":"e1","aggregate_version":88614,"payload_json":"{\"id\":\"e1\"}","extra":true}`)
	env, err := Decode(raw)
	require.NoError(t, err)
	require.Equal(t, "e1", env.GetEventId())
	require.Equal(t, "u1", env.GetUserId())
	require.Equal(t, int64(88614), env.GetAggregateVersion())
	require.JSONEq(t, `{"id":"e1"}`, env.GetPayloadJson())
}

func TestEncodeUsesSnakeCaseNames(t *testing.T) {
	raw, err := Encode(mustDecode(t, `{"event_id":"e1","user_id":"u1","payload_json":"{}"}`))
	require.NoError(t, err)
	require.Contains(t, string(raw), `"event_id":"e1"`)
	require.Contains(t, string(raw), `"payload_json":"{}"`)
}

func mustDecode(t *testing.T, raw string) *ledgerv1.EventEnvelope {
	t.Helper()
	env, err := Decode([]byte(raw))
	require.NoError(t, err)
	return env
}
