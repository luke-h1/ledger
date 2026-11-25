package http

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"sync"

	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const refreshCookieName = "refresh_token"

type credentials struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

func (s *Server) signup(w http.ResponseWriter, r *http.Request) {
	var body credentials
	if !s.decode(w, r, &body) {
		return
	}
	res, err := s.Auth.SignUp(r.Context(), &ledgerv1.SignUpRequest{
		Email: body.Email, Password: body.Password, DisplayName: body.DisplayName,
	})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	s.provision(r.Context(), res.GetToken())
	s.writeSession(w, http.StatusCreated, res.GetToken())
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var body credentials
	if !s.decode(w, r, &body) {
		return
	}
	res, err := s.Auth.Login(r.Context(), &ledgerv1.LoginRequest{Email: body.Email, Password: body.Password, ClientIp: clientIP(r)})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	s.provision(r.Context(), res.GetToken())
	s.writeSession(w, http.StatusOK, res.GetToken())
}

func (s *Server) refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(refreshCookieName)
	if err != nil || cookie.Value == "" {
		s.problem(w, http.StatusUnauthorized, "missing refresh token")
		return
	}
	res, err := s.Auth.Refresh(r.Context(), &ledgerv1.RefreshRequest{RefreshToken: cookie.Value})
	if status.Code(err) == codes.Unauthenticated {
		s.setRefreshCookie(w, "", -1)
		s.problem(w, http.StatusUnauthorized, "invalid or expired refresh token")
		return
	}
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	s.writeSession(w, http.StatusOK, res.GetToken())
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(refreshCookieName); err == nil && cookie.Value != "" {
		if _, err := s.Auth.Logout(r.Context(), &ledgerv1.LogoutRequest{RefreshToken: cookie.Value}); err != nil {
			slog.WarnContext(r.Context(), "logout", "err", err.Error())
		}
	}
	s.setRefreshCookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	res, err := s.Accounts.GetProfile(r.Context(), &ledgerv1.GetProfileRequest{UserId: userID(r)})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	p := res.GetProfile()
	writeJSON(w, http.StatusOK, map[string]string{"id": p.GetUserId(), "email": p.GetEmail(), "display_name": p.GetDisplayName(), "scope": p.GetScope()})
}

func (s *Server) provision(ctx context.Context, token *ledgerv1.TokenPair) {
	var wg sync.WaitGroup
	wg.Go(func() {
		assets, err := s.allAssets(ctx)
		if err != nil {
			slog.WarnContext(ctx, "provision assets", "err", err.Error())
			return
		}
		ids := make([]string, 0, len(assets))
		for _, asset := range assets {
			ids = append(ids, asset.GetId())
		}
		_, err = s.Accounts.EnsureProfile(ctx, &ledgerv1.EnsureProfileRequest{
			UserId: token.GetUserId(), Email: token.GetEmail(), DisplayName: token.GetDisplayName(), Scope: token.GetScope(), AssetIds: ids,
		})
		if err != nil {
			slog.WarnContext(ctx, "provision profile", "user", token.GetUserId(), "err", err.Error())
		}
	})
	wg.Go(func() {
		if _, err := s.Ledger.EnsureUserAccounts(ctx, &ledgerv1.EnsureUserAccountsRequest{UserId: token.GetUserId()}); err != nil {
			slog.WarnContext(ctx, "provision ledger accounts", "user", token.GetUserId(), "err", err.Error())
		}
	})
	wg.Wait()
}

func (s *Server) writeSession(w http.ResponseWriter, code int, token *ledgerv1.TokenPair) {
	s.setRefreshCookie(w, token.GetRefreshToken(), int(s.RefreshTTL.Seconds()))
	writeJSON(w, code, map[string]any{
		"access_token": token.GetAccessToken(),
		"token_type":   token.GetTokenType(),
		"expires_in":   token.GetExpiresIn(),
		"user": map[string]string{
			"id": token.GetUserId(), "email": token.GetEmail(), "display_name": token.GetDisplayName(), "scope": token.GetScope(),
		},
	})
}

func (s *Server) setRefreshCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    value,
		Path:     "/v1/auth",
		HttpOnly: true,
		Secure:   s.Secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   maxAge,
	})
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
