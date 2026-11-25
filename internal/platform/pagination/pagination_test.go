package pagination

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParsePageDefaults(t *testing.T) {
	page, limit, err := ParsePage(url.Values{})
	require.NoError(t, err)
	require.Equal(t, 1, page)
	require.Equal(t, 20, limit)
}

func TestParsePageReadsPageAndCapsLimit(t *testing.T) {
	page, limit, err := ParsePage(url.Values{"page": {"3"}, "limit": {"500"}})
	require.NoError(t, err)
	require.Equal(t, 3, page)
	require.Equal(t, 100, limit)
}

func TestParseRejectsBadInput(t *testing.T) {
	for name, tc := range map[string]struct {
		q    url.Values
		want string
	}{
		"mixed":       {url.Values{"page": {"1"}, "cursor": {"abc"}}, "page and cursor are mutually exclusive"},
		"page zero":   {url.Values{"page": {"0"}}, "page must be >= 1"},
		"limit zero":  {url.Values{"limit": {"0"}}, "limit must be >= 1"},
		"limit words": {url.Values{"limit": {"ten"}}, "limit must be >= 1"},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := ParsePage(tc.q)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestParsePageRejectsCursor(t *testing.T) {
	_, _, err := ParsePage(url.Values{"cursor": {"abc"}})
	require.EqualError(t, err, "this endpoint uses page pagination")
}

func TestParseCursorRejectsPage(t *testing.T) {
	_, _, err := ParseCursor(url.Values{"page": {"2"}})
	require.EqualError(t, err, "this endpoint uses cursor pagination")
}

func TestParseCursorReadsCursor(t *testing.T) {
	cursor, limit, err := ParseCursor(url.Values{"cursor": {"abc"}, "limit": {"5"}})
	require.NoError(t, err)
	require.Equal(t, "abc", cursor)
	require.Equal(t, 5, limit)
}

func TestClampLimit(t *testing.T) {
	require.Equal(t, 20, ClampLimit(0))
	require.Equal(t, 20, ClampLimit(-3))
	require.Equal(t, 7, ClampLimit(7))
	require.Equal(t, 100, ClampLimit(1000))
}

func TestKeysetRoundTrip(t *testing.T) {
	enc, err := EncodeKeyset("2026-01-01T00:00:00Z", "abc")
	require.NoError(t, err)
	parts, err := DecodeKeyset(enc)
	require.NoError(t, err)
	require.Equal(t, []any{"2026-01-01T00:00:00Z", "abc"}, parts)
}

func TestDecodeKeysetRejectsGarbage(t *testing.T) {
	for _, cursor := range []string{"!!!", "bm90LWpzb24", "eyJ2Ijo5LCJrIjpbXX0"} {
		_, err := DecodeKeyset(cursor)
		require.ErrorIs(t, err, ErrBadCursor, cursor)
	}
}

func TestPageInfoCountsPages(t *testing.T) {
	info := PageInfo(1, 20, 41)
	require.Equal(t, 3, *info.TotalPages)
	require.Equal(t, 0, *PageInfo(1, 20, 0).TotalPages)
}
