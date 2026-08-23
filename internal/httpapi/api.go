package httpapi

import (
	"encoding/json"
	"errors"
	"github.com/11DingKing/ab-quality-go-base/internal/apperrors"
	"github.com/11DingKing/ab-quality-go-base/internal/auth"
	"github.com/11DingKing/ab-quality-go-base/internal/config"
	"github.com/11DingKing/ab-quality-go-base/internal/domain"
	"github.com/11DingKing/ab-quality-go-base/internal/repository"
	"net/http"
	"strings"
)

type API struct {
	cfg   config.Config
	repos *repository.Repos
	auth  *auth.Service
}

func New(c config.Config, r *repository.Repos, a *auth.Service) *API {
	return &API{cfg: c, repos: r, auth: a}
}
func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})
	mux.HandleFunc("POST /v1/auth/login", a.login)
	mux.HandleFunc("POST /v1/auth/logout", a.logout)
	mux.HandleFunc("POST /v1/versions", a.createVersion)
	mux.HandleFunc("POST /v1/versions/publish", a.publishVersion)
	mux.HandleFunc("POST /v1/batches", a.createBatch)
	return requestID(mux)
}
func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-ID", r.Header.Get("X-Request-ID"))
		next.ServeHTTP(w, r)
	})
}
func (a *API) user(r *http.Request) (domain.User, error) {
	h := r.Header.Get("Authorization")
	if !strings.HasPrefix(h, "Bearer ") {
		return domain.User{}, apperrors.ErrUnauthorized
	}
	return a.auth.Authenticate(r.Context(), strings.TrimPrefix(h, "Bearer "))
}
func writeErr(w http.ResponseWriter, err error) {
	code := http.StatusInternalServerError
	if errors.Is(err, apperrors.ErrUnauthorized) {
		code = http.StatusUnauthorized
	}
	if errors.Is(err, apperrors.ErrForbidden) {
		code = http.StatusForbidden
	}
	if errors.Is(err, apperrors.ErrConflict) || errors.Is(err, apperrors.ErrInvalidState) {
		code = http.StatusConflict
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}
func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Password string }
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeErr(w, apperrors.ErrUnauthorized)
		return
	}
	token, u, err := a.auth.Login(r.Context(), in.Email, in.Password)
	if err != nil {
		writeErr(w, err)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"token": token, "role": u.Role})
}
func (a *API) logout(w http.ResponseWriter, r *http.Request) {
	h := r.Header.Get("Authorization")
	if !strings.HasPrefix(h, "Bearer ") {
		writeErr(w, apperrors.ErrUnauthorized)
		return
	}
	if err := a.auth.Logout(r.Context(), strings.TrimPrefix(h, "Bearer ")); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (a *API) createVersion(w http.ResponseWriter, r *http.Request) {
	u, err := a.user(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	if u.Role != domain.RoleMerchant {
		writeErr(w, apperrors.ErrForbidden)
		return
	}
	var v domain.ProductVersion
	if json.NewDecoder(r.Body).Decode(&v) != nil {
		writeErr(w, apperrors.ErrInvalidState)
		return
	}
	out, err := a.repos.CreateVersion(r.Context(), u, v)
	if err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(out)
}
func (a *API) publishVersion(w http.ResponseWriter, r *http.Request) {
	u, err := a.user(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var in struct{ ID, Version int64 }
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeErr(w, apperrors.ErrInvalidState)
		return
	}
	if err := a.repos.PublishVersion(r.Context(), u, in.ID, in.Version); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (a *API) createBatch(w http.ResponseWriter, r *http.Request) {
	u, err := a.user(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	var b domain.Batch
	if json.NewDecoder(r.Body).Decode(&b) != nil {
		writeErr(w, apperrors.ErrInvalidState)
		return
	}
	out, err := a.repos.CreateBatch(r.Context(), u, b)
	if err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(out)
}
