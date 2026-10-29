package pagination

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseRejectsMixed(t *testing.T) {
	q := url.Values{}
	q.Set("page", "1")
	q.Set("cursor", "abc")
	_, err := Parse(q)
	require.ErrorIs(t, err, ErrMixed)
}

func TestParsePageDefaults(t *testing.T) {
	got, err := Parse(url.Values{})
	require.NoError(t, err)
	require.Equal(t, StylePage, got.Style)
	require.Equal(t, 1, got.Page)
	require.Equal(t, DefaultLimit, got.Limit)
}

func TestKeysetRoundTrip(t *testing.T) {
	enc, err := EncodeKeyset("2026-01-01T00:00:00Z", "abc")
	require.NoError(t, err)
	parts, err := DecodeKeyset(enc)
	require.NoError(t, err)
	require.Equal(t, "2026-01-01T00:00:00Z", parts[0])
	require.Equal(t, "abc", parts[1])
}

func TestParsePageRejectsCursor(t *testing.T) {
	q := url.Values{}
	q.Set("cursor", "abc")
	_, _, err := ParsePage(q)
	require.ErrorIs(t, err, ErrCursorNotSupported)
}

func TestParseCursorRejectsPage(t *testing.T) {
	q := url.Values{}
	q.Set("page", "2")
	_, _, err := ParseCursor(q)
	require.ErrorIs(t, err, ErrPageNotSupported)
}

func TestCursorMode(t *testing.T) {
	q := url.Values{}
	q.Set("cursor", "")
	q.Set("limit", "500")
	got, err := Parse(q)
	require.NoError(t, err)
	require.Equal(t, StyleCursor, got.Style)
	require.Equal(t, MaxLimit, got.Limit)
}
