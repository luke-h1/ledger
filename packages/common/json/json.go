package json

import (
	"encoding/json"
	"net/http"
)

type Problem struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`
}

func Write(w http.ResponseWriter, status int, title, detail string) {
	p := Problem{
		Type:   "https://ledger.dev/problems/" + slug(status),
		Title:  title,
		Status: status,
		Detail: detail,
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(p)
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func slug(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "bad-request"

	case http.StatusUnauthorized:
		return "unauthorized"

	case http.StatusForbidden:
		return "forbidden"

	case http.StatusNotFound:
		return "not-found"

	case http.StatusConflict:
		return "conflict"

	case http.StatusTooManyRequests:
		return "locked"

	default:
		return "error"
	}
}
