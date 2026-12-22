package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/clt-coding/TeamON/backend/internal/domain"
	"github.com/clt-coding/TeamON/backend/internal/http/httpx"
	"github.com/clt-coding/TeamON/backend/internal/service"
)

// AuthService is what the auth handlers need (implemented by *service.AuthService).
type AuthService interface {
	StartEmailAuth(ctx context.Context, in service.StartEmailInput) error
	VerifyEmailCode(ctx context.Context, in service.VerifyEmailInput) (*service.AuthResult, error)
	LoginWithPassword(ctx context.Context, in service.LoginInput) (*service.AuthResult, error)
	CompleteRegistration(ctx context.Context, in service.RegisterInput) (*service.AuthResult, error)
	Refresh(ctx context.Context, refreshToken string) (*service.AuthResult, error)
	Logout(ctx context.Context, refreshToken string) error
	Me(ctx context.Context, userID string) (*domain.User, error)
	DeleteAccount(ctx context.Context, userID string) error
}

const (
	// The refresh token lives in an httpOnly cookie that JavaScript can't
	// read, sent only to the auth endpoints.
	RefreshCookieName = "teamon_refresh"
	refreshCookiePath = "/api/v1/auth"

	maxBodyBytes = 1 << 20 // 1 MiB
)

type AuthOptions struct {
	// SecureCookies sets the Secure flag (HTTPS only). Off in development.
	SecureCookies bool
	// SameSite of the refresh cookie. Lax (the default) works when the
	// frontend and API share a site (e.g. teamon.games + api.teamon.games, or two
	// localhost ports); None is needed when they are on different sites.
	SameSite http.SameSite
	// TrustProxy takes the client IP from X-Forwarded-For. Turn on only
	// behind a proxy that sets it (Cloud Run, Render, Heroku…).
	TrustProxy bool
}

type Auth struct {
	svc  AuthService
	opts AuthOptions
	log  *slog.Logger
}

func NewAuth(svc AuthService, opts AuthOptions, log *slog.Logger) *Auth {
	if opts.SameSite == 0 {
		opts.SameSite = http.SameSiteLaxMode
	}
	return &Auth{svc: svc, opts: opts, log: log}
}

// StartEmail handles POST /api/v1/auth/email/start {"email", "language"}.
func (h *Auth) StartEmail(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Language string `json:"language"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	err := h.svc.StartEmailAuth(r.Context(), service.StartEmailInput{
		Email:    req.Email,
		Language: req.Language,
		Client:   h.clientInfo(r),
	})
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusAccepted, map[string]string{"status": "code_sent"})
}

// VerifyEmail handles POST /api/v1/auth/email/verify {"email", "code"}.
func (h *Auth) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	res, err := h.svc.VerifyEmailCode(r.Context(), service.VerifyEmailInput{
		Email:  req.Email,
		Code:   req.Code,
		Client: h.clientInfo(r),
	})
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	h.setRefreshCookie(w, res.RefreshToken, res.RefreshTokenExpiresAt)
	httpx.WriteJSON(w, http.StatusOK, authResponse(res))
}

// Login handles POST /api/v1/auth/login {"email", "password"}.
func (h *Auth) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	res, err := h.svc.LoginWithPassword(r.Context(), service.LoginInput{
		Email:    req.Email,
		Password: req.Password,
		Client:   h.clientInfo(r),
	})
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	h.setRefreshCookie(w, res.RefreshToken, res.RefreshTokenExpiresAt)
	httpx.WriteJSON(w, http.StatusOK, authResponse(res))
}

// Register handles POST /api/v1/auth/register
// {"username", "password", "passwordConfirm", "birthDate"?} for a signed-in user.
func (h *Auth) Register(w http.ResponseWriter, r *http.Request) {
	auth, ok := httpx.AuthFrom(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "sign in first")
		return
	}
	var req struct {
		Username        string  `json:"username"`
		Password        string  `json:"password"`
		PasswordConfirm string  `json:"passwordConfirm"`
		BirthDate       *string `json:"birthDate"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	res, err := h.svc.CompleteRegistration(r.Context(), service.RegisterInput{
		UserID:          auth.UserID,
		SessionID:       auth.SessionID,
		Username:        req.Username,
		Password:        req.Password,
		PasswordConfirm: req.PasswordConfirm,
		BirthDate:       req.BirthDate,
	})
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, authResponse(res))
}

// Refresh handles POST /api/v1/auth/refresh (refresh token from the cookie).
func (h *Auth) Refresh(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.Refresh(r.Context(), refreshTokenFrom(r))
	if err != nil {
		if errors.Is(err, domain.ErrInvalidSession) {
			h.clearRefreshCookie(w)
		}
		h.writeError(w, r, err)
		return
	}
	h.setRefreshCookie(w, res.RefreshToken, res.RefreshTokenExpiresAt)
	httpx.WriteJSON(w, http.StatusOK, authResponse(res))
}

// Logout handles POST /api/v1/auth/logout.
func (h *Auth) Logout(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Logout(r.Context(), refreshTokenFrom(r)); err != nil {
		h.writeError(w, r, err)
		return
	}
	h.clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// Me handles GET /api/v1/me.
func (h *Auth) Me(w http.ResponseWriter, r *http.Request) {
	auth, ok := httpx.AuthFrom(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "sign in first")
		return
	}
	user, err := h.svc.Me(r.Context(), auth.UserID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]userJSON{"user": toUserJSON(user)})
}

// DeleteMe handles DELETE /api/v1/me: deletes the signed-in user's account
// and all their data, for good.
func (h *Auth) DeleteMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := signedInUser(w, r)
	if !ok {
		return
	}
	if err := h.svc.DeleteAccount(r.Context(), userID); err != nil {
		h.writeError(w, r, err)
		return
	}
	h.clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// --- responses ---------------------------------------------------------------

type userJSON struct {
	ID                   string    `json:"id"`
	Email                string    `json:"email"`
	Username             *string   `json:"username"`
	Role                 string    `json:"role"`
	EmailVerified        bool      `json:"emailVerified"`
	RegistrationComplete bool      `json:"registrationComplete"`
	CreatedAt            time.Time `json:"createdAt"`
}

func toUserJSON(u *domain.User) userJSON {
	return userJSON{
		ID:                   u.ID,
		Email:                u.Email,
		Username:             u.Username,
		Role:                 string(u.Role),
		EmailVerified:        u.EmailVerifiedAt != nil,
		RegistrationComplete: u.RegistrationComplete(),
		CreatedAt:            u.CreatedAt,
	}
}

type authJSON struct {
	AccessToken          string    `json:"accessToken"`
	AccessTokenExpiresAt time.Time `json:"accessTokenExpiresAt"`
	User                 userJSON  `json:"user"`
}

func authResponse(res *service.AuthResult) authJSON {
	return authJSON{
		AccessToken:          res.AccessToken,
		AccessTokenExpiresAt: res.AccessTokenExpiresAt,
		User:                 toUserJSON(res.User),
	}
}

// --- errors ------------------------------------------------------------------

type errorMapping struct {
	status int
	code   string
}

var errorMappings = map[error]errorMapping{
	domain.ErrInvalidEmail:         {http.StatusBadRequest, "invalid_email"},
	domain.ErrInvalidUsername:      {http.StatusBadRequest, "invalid_username"},
	domain.ErrWeakPassword:         {http.StatusBadRequest, "weak_password"},
	domain.ErrPasswordMismatch:     {http.StatusBadRequest, "password_mismatch"},
	domain.ErrInvalidCode:          {http.StatusBadRequest, "invalid_code"},
	domain.ErrTooManyAttempts:      {http.StatusTooManyRequests, "too_many_attempts"},
	domain.ErrRateLimited:          {http.StatusTooManyRequests, "rate_limited"},
	domain.ErrEmailNotSent:         {http.StatusServiceUnavailable, "email_not_sent"},
	domain.ErrUsernameTaken:        {http.StatusConflict, "username_taken"},
	domain.ErrRegistrationComplete: {http.StatusConflict, "registration_complete"},
	domain.ErrInvalidSession:       {http.StatusUnauthorized, "invalid_session"},
	domain.ErrInvalidCredentials:   {http.StatusUnauthorized, "invalid_credentials"},
	domain.ErrAccountLocked:        {http.StatusTooManyRequests, "account_locked"},
	domain.ErrNotFound:             {http.StatusNotFound, "not_found"},
}

// writeError turns a domain error into its HTTP response. Anything else is
// returned as a generic 500, without internal details. Every 5xx is logged
// with the full error (e.g. the email provider's answer).
func (h *Auth) writeError(w http.ResponseWriter, r *http.Request, err error) {
	var fe *domain.FieldError
	if errors.As(err, &fe) {
		httpx.WriteJSON(w, http.StatusBadRequest, httpx.ErrorBody{Error: fe.Message, Code: "invalid_field", Field: fe.Field})
		return
	}
	for target, m := range errorMappings {
		if errors.Is(err, target) {
			if m.status >= http.StatusInternalServerError {
				h.log.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
			}
			httpx.WriteError(w, m.status, m.code, target.Error())
			return
		}
	}
	h.log.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "something went wrong, try again later")
}

// --- helpers -----------------------------------------------------------------

// decodeJSON reads a JSON body into v, or writes a 400 and returns false.
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return false
	}
	return true
}

func (h *Auth) clientInfo(r *http.Request) service.ClientInfo {
	return service.ClientInfo{IP: h.clientIP(r), UserAgent: r.UserAgent()}
}

// clientIP returns the caller's IP, or "" if it can't be parsed.
//
// Behind a trusted proxy it uses the last X-Forwarded-For address: proxies
// (Cloud Run, Render…) append the IP they saw to whatever the client sent,
// so only the last entry can't be forged. The first one is whatever the
// client put there, and trusting it would let anyone dodge the per-IP limits.
func (h *Auth) clientIP(r *http.Request) string {
	if h.opts.TrustProxy {
		if values := r.Header.Values("X-Forwarded-For"); len(values) > 0 {
			hops := strings.Split(values[len(values)-1], ",")
			if ip := net.ParseIP(strings.TrimSpace(hops[len(hops)-1])); ip != nil {
				return ip.String()
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.String()
	}
	return ""
}

func refreshTokenFrom(r *http.Request) string {
	c, err := r.Cookie(RefreshCookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

// Secure is off only in development (plain http://localhost, where Safari
// drops Secure cookies); config.SecureCookies turns it on everywhere else.
func (h *Auth) setRefreshCookie(w http.ResponseWriter, token string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure set from config, see above

		Name:     RefreshCookieName,
		Value:    token,
		Path:     refreshCookiePath,
		Expires:  expiresAt,
		MaxAge:   int(time.Until(expiresAt).Seconds()),
		HttpOnly: true,
		Secure:   h.opts.SecureCookies,
		SameSite: h.opts.SameSite,
	})
}

func (h *Auth) clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure set from config, see setRefreshCookie

		Name:     RefreshCookieName,
		Value:    "",
		Path:     refreshCookiePath,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.opts.SecureCookies,
		SameSite: h.opts.SameSite,
	})
}
