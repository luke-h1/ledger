package pagination

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
)

const (
	DefaultLimit = 20
	MaxLimit     = 100
	StylePage    = "page"
	StyleCursor  = "cursor"
)

var ErrMixed = errors.New("page and cursor are mutually exclusive")
var ErrBadPage = errors.New("page must be >= 1")
var ErrBadCursor = errors.New("invalid cursor")
var ErrPageNotSupported = errors.New("this endpoint uses cursor pagination")
var ErrCursorNotSupported = errors.New("this endpoint uses page pagination")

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
		Style:      StylePage,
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
		Style:      StyleCursor,
		Limit:      limit,
		NextCursor: nextPointer,
		HasMore:    &hasMore,
	}
}

type Query struct {
	Style  string
	Page   int
	Cursor string
	Limit  int
}

func ParsePage(values url.Values) (page, limit int, err error) {
	_, pageSet := values["page"]
	_, cursorSet := values["cursor"]

	if pageSet && cursorSet {
		return 0, 0, ErrMixed
	}

	if cursorSet {
		return 0, 0, ErrCursorNotSupported
	}

	limit, err = parseLimit(values.Get("limit"))

	if err != nil {
		return 0, 0, err
	}

	page = 1
	if pageSet {
		page, err = strconv.Atoi(values.Get("page"))
		if err != nil || page < 1 {
			return 0, 0, ErrBadPage
		}
	}
	return page, limit, nil
}

func ParseCursor(values url.Values) (cursor string, limit int, err error) {
	_, pageSet := values["page"]
	_, cursorSet := values["cursor"]

	if pageSet && cursorSet {
		return "", 0, ErrMixed
	}

	if pageSet {
		return "", 0, ErrPageNotSupported
	}

	limit, err = parseLimit(values.Get("limit"))
	if err != nil {
		return "", 0, err
	}

	if cursorSet {
		cursor = values.Get("cursor")
	}
	return cursor, limit, nil
}

func Parse(values url.Values) (Query, error) {
	_, pageSet := values["page"]
	_, cursorSet := values["cursor"]

	if pageSet && cursorSet {
		return Query{}, ErrMixed
	}

	limit, err := parseLimit(values.Get("limit"))
	if err != nil {
		return Query{}, err
	}

	if cursorSet {
		return Query{Style: StyleCursor, Cursor: values.Get("cursor"), Limit: limit}, nil
	}

	page := 1

	if pageSet {
		page, err = strconv.Atoi(values.Get("page"))
		if err != nil || page < 1 {
			return Query{}, ErrBadPage
		}
	}
	return Query{Style: StylePage, Page: page, Limit: limit}, nil
}

func parseLimit(raw string) (int, error) {
	if raw == "" {
		return DefaultLimit, nil
	}

	n, err := strconv.Atoi(raw)

	if err != nil || n < 1 {
		return 0, errors.New("limit must be >= 1")
	}

	if n > MaxLimit {
		n = MaxLimit
	}

	return n, nil
}

type keyset struct {
	V int `json:"v"`
	K any `json:"k"`
}

func EncodeKeyset(parts ...any) (string, error) {
	b, err := json.Marshal(keyset{V: 1, K: parts})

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

	if err := json.Unmarshal(raw, &ks); err != nil || ks.V != 1 {
		return nil, ErrBadCursor
	}

	items, ok := ks.K.([]any)
	if !ok {
		return nil, ErrBadCursor
	}
	return items, nil
}
