package pagination

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
)

const (
	defaultLimit = 20
	maxLimit     = 100
	stylePage    = "page"
	styleCursor  = "cursor"
)

var (
	ErrBadCursor          = errors.New("invalid cursor")
	errMixed              = errors.New("page and cursor are mutually exclusive")
	errBadPage            = errors.New("page must be >= 1")
	errBadLimit           = errors.New("limit must be >= 1")
	errPageNotSupported   = errors.New("this endpoint uses cursor pagination")
	errCursorNotSupported = errors.New("this endpoint uses page pagination")
)

func ClampLimit(limit int32) int {
	if limit < 1 {
		return defaultLimit
	}
	return min(int(limit), maxLimit)
}

type Info struct {
	Style      string  `json:"style"`
	Page       int     `json:"page,omitempty"`
	Limit      int     `json:"limit"`
	TotalCount *int64  `json:"total_count,omitempty"`
	TotalPages *int    `json:"total_pages,omitempty"`
	NextCursor *string `json:"next_cursor"`
	HasMore    *bool   `json:"has_more,omitempty"`
}

func PageInfo(page, limit int, total int64) Info {
	pages := int((total + int64(limit) - 1) / int64(limit))

	if total == 0 {
		pages = 0
	}

	return Info{
		Style:      stylePage,
		Page:       page,
		Limit:      limit,
		TotalCount: &total,
		TotalPages: &pages,
	}
}

func CursorInfo(limit int, next string, hasMore bool) Info {
	var nextPointer *string

	if next != "" {
		nextPointer = &next
	}

	return Info{
		Style:      styleCursor,
		Limit:      limit,
		NextCursor: nextPointer,
		HasMore:    &hasMore,
	}
}

type query struct {
	Page   int
	Cursor string
	Limit  int
}

func ParsePage(values url.Values) (page, limit int, err error) {
	if has(values, "cursor") && !has(values, "page") {
		return 0, 0, errCursorNotSupported
	}
	q, err := parse(values)
	return q.Page, q.Limit, err
}

func ParseCursor(values url.Values) (cursor string, limit int, err error) {
	if has(values, "page") && !has(values, "cursor") {
		return "", 0, errPageNotSupported
	}
	q, err := parse(values)
	return q.Cursor, q.Limit, err
}

func parse(values url.Values) (query, error) {
	pageSet, cursorSet := has(values, "page"), has(values, "cursor")
	if pageSet && cursorSet {
		return query{}, errMixed
	}

	limit, err := parseLimit(values.Get("limit"))
	if err != nil {
		return query{}, err
	}

	if cursorSet {
		return query{Cursor: values.Get("cursor"), Limit: limit}, nil
	}

	page := 1
	if pageSet {
		page, err = strconv.Atoi(values.Get("page"))
		if err != nil || page < 1 {
			return query{}, errBadPage
		}
	}
	return query{Page: page, Limit: limit}, nil
}

func has(values url.Values, key string) bool {
	_, ok := values[key]
	return ok
}

func parseLimit(raw string) (int, error) {
	if raw == "" {
		return defaultLimit, nil
	}

	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, errBadLimit
	}

	return min(n, maxLimit), nil
}

const keysetVersion = 1

type keyset struct {
	V int   `json:"v"`
	K []any `json:"k"`
}

func EncodeKeyset(parts ...any) (string, error) {
	b, err := json.Marshal(keyset{V: keysetVersion, K: parts})
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func DecodeKeyset(s string) ([]any, error) {
	if s == "" {
		return nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, ErrBadCursor
	}
	var ks keyset
	if err := json.Unmarshal(raw, &ks); err != nil || ks.V != keysetVersion || ks.K == nil {
		return nil, ErrBadCursor
	}
	return ks.K, nil
}
