package claims

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	ScopeUser  = "user"
	ScopeAdmin = "admin"

	stepUpWindow = 5 * time.Minute
)

type Claims struct {
	jwt.RegisteredClaims
	Scope    string   `json:"scope"`
	SID      string   `json:"sid"`
	AMR      []string `json:"amr,omitempty"`
	StepUpAt int64    `json:"step_up_at,omitempty"`
}

func (c *Claims) SteppedUp(now time.Time) bool {
	return c.StepUpAt > 0 && now.Sub(time.Unix(c.StepUpAt, 0)) < stepUpWindow
}
