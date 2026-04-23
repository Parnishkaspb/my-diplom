package httptransport

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"my-diplom/internal/repo"
	"my-diplom/internal/service"

	"github.com/rs/zerolog"
)

type fakeUserRepoForHandler struct {
	byLogin map[string]*repo.User
	byID    map[int64]*repo.User
}

func (f *fakeUserRepoForHandler) Create(_ context.Context, _ *repo.User) error { return nil }
func (f *fakeUserRepoForHandler) GetByLogin(_ context.Context, login string) (*repo.User, error) {
	u, ok := f.byLogin[login]
	if !ok {
		return nil, repo.ErrUserNotFound
	}
	return u, nil
}
func (f *fakeUserRepoForHandler) GetByID(_ context.Context, id int64) (*repo.User, error) {
	u, ok := f.byID[id]
	if !ok {
		return nil, repo.ErrUserNotFound
	}
	return u, nil
}

func TestParseInsestitionFilter(t *testing.T) {
	tests := []struct {
		name       string
		rawQuery   string
		wantErr    string
		wantStatus string
		wantSort   string
	}{
		{name: "defaults", rawQuery: "", wantStatus: "all", wantSort: "money_start_desc"},
		{name: "valid full", rawQuery: "status=confirmed&sort=money_end_asc&date_from=2026-01-01&date_to=2026-12-31", wantStatus: "confirmed", wantSort: "money_end_asc"},
		{name: "invalid status", rawQuery: "status=bad", wantErr: "status must be one of"},
		{name: "invalid sort", rawQuery: "sort=bad", wantErr: "sort must be one of"},
		{name: "invalid date_from", rawQuery: "date_from=01-01-2026", wantErr: "date_from must be in YYYY-MM-DD format"},
		{name: "invalid date_to", rawQuery: "date_to=01-01-2026", wantErr: "date_to must be in YYYY-MM-DD format"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/insestitions/me?"+tt.rawQuery, nil)
			filter, err := parseInsestitionFilter(req)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("expected error containing %q, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if filter.Status != tt.wantStatus || filter.SortBy != tt.wantSort {
				t.Fatalf("unexpected filter: %+v", filter)
			}
		})
	}
}

func TestRequestsValidation(t *testing.T) {
	tests := []struct {
		name    string
		checkFn func() error
		wantErr bool
	}{
		{
			name: "register valid",
			checkFn: func() error {
				r := registerRequest{Name: "A", Surname: "B", Login: "login", Password: "secret"}
				return r.Validate()
			},
		},
		{
			name: "register invalid",
			checkFn: func() error {
				r := registerRequest{Name: "", Surname: "B", Login: "lo", Password: "123"}
				return r.Validate()
			},
			wantErr: true,
		},
		{
			name: "login valid",
			checkFn: func() error {
				r := loginRequest{Login: "login", Password: "x"}
				return r.Validate()
			},
		},
		{
			name: "login invalid",
			checkFn: func() error {
				r := loginRequest{Login: "x", Password: ""}
				return r.Validate()
			},
			wantErr: true,
		},
		{
			name: "acl valid",
			checkFn: func() error {
				r := createACLNameRequest{Name: "name"}
				return r.Validate()
			},
		},
		{
			name: "acl invalid",
			checkFn: func() error {
				r := createACLNameRequest{Name: ""}
				return r.Validate()
			},
			wantErr: true,
		},
		{
			name: "nursery valid",
			checkFn: func() error {
				r := createNurseryRequest{Name: "n"}
				return r.Validate()
			},
		},
		{
			name: "nursery invalid",
			checkFn: func() error {
				r := createNurseryRequest{Name: ""}
				return r.Validate()
			},
			wantErr: true,
		},
		{
			name: "percent valid",
			checkFn: func() error {
				r := createNurseryPercentRequest{Percent: 10, Months: 1}
				return r.Validate()
			},
		},
		{
			name: "percent invalid",
			checkFn: func() error {
				r := createNurseryPercentRequest{Percent: 0, Months: 0}
				return r.Validate()
			},
			wantErr: true,
		},
		{
			name: "insestition start valid",
			checkFn: func() error {
				r := startInsestitionRequest{PercentID: 1, MoneyStart: 1, StartInvestition: "2026-01-01"}
				return r.Validate()
			},
		},
		{
			name: "insestition start invalid",
			checkFn: func() error {
				r := startInsestitionRequest{PercentID: 0, MoneyStart: 0, StartInvestition: ""}
				return r.Validate()
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.checkFn()
			if tt.wantErr && err == nil {
				t.Fatalf("expected validation error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}

func TestHelpers(t *testing.T) {
	t.Run("parse id", func(t *testing.T) {
		tests := []struct {
			raw     string
			wantErr bool
		}{
			{raw: "123"},
			{raw: "abc", wantErr: true},
		}
		for _, tt := range tests {
			_, err := parseIDFromPath(tt.raw)
			if tt.wantErr && err == nil {
				t.Fatalf("expected error for %q", tt.raw)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error for %q: %v", tt.raw, err)
			}
		}
	})

	t.Run("decode json with unknown field", func(t *testing.T) {
		body := strings.NewReader(`{"login":"u","password":"p","x":"bad"}`)
		req := httptest.NewRequest(http.MethodPost, "/login", body)
		var dst loginRequest
		err := decodeJSON(req, &dst)
		if err == nil {
			t.Fatalf("expected unknown field error")
		}
	})

	t.Run("normalize request", func(t *testing.T) {
		r := registerRequest{Name: " a ", Surname: " b ", Patronymic: " c ", Login: " d ", Phone: " e "}
		r.normalize()
		if r.Name != "a" || r.Surname != "b" || r.Patronymic != "c" || r.Login != "d" || r.Phone != "e" {
			t.Fatalf("normalize failed: %+v", r)
		}
	})

	t.Run("write json and error", func(t *testing.T) {
		rr := httptest.NewRecorder()
		writeJSON(rr, http.StatusCreated, map[string]string{"a": "b"})
		if rr.Code != http.StatusCreated {
			t.Fatalf("unexpected status: %d", rr.Code)
		}
		if !strings.Contains(rr.Body.String(), `"a":"b"`) {
			t.Fatalf("unexpected body: %s", rr.Body.String())
		}

		rr = httptest.NewRecorder()
		writeError(rr, http.StatusBadRequest, "bad")
		if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), `"error":"bad"`) {
			t.Fatalf("unexpected error body: %d %s", rr.Code, rr.Body.String())
		}
	})
}

func TestAuthMiddleware(t *testing.T) {
	user := &repo.User{ID: 1, Login: "u", Password: service.HashPassword("p")}
	userRepo := &fakeUserRepoForHandler{
		byLogin: map[string]*repo.User{"u": user},
		byID:    map[int64]*repo.User{1: {ID: 1, Login: "u"}},
	}
	authSvc := service.NewAuthService(userRepo, time.Hour)
	token, _, err := authSvc.Login(context.Background(), "u", "p")
	if err != nil {
		t.Fatalf("login for token: %v", err)
	}

	h := &Handler{
		auth:       authSvc,
		cookieName: "session",
		logger:     zerolog.Nop(),
	}

	tests := []struct {
		name       string
		cookie     *http.Cookie
		wantStatus int
	}{
		{name: "no cookie", wantStatus: http.StatusUnauthorized},
		{name: "invalid token", cookie: &http.Cookie{Name: "session", Value: "bad"}, wantStatus: http.StatusUnauthorized},
		{name: "success", cookie: &http.Cookie{Name: "session", Value: token}, wantStatus: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if _, ok := userFromContext(r.Context()); !ok {
					t.Fatalf("user not set to context")
				}
				writeJSON(w, http.StatusOK, map[string]string{"ok": "1"})
			})

			req := httptest.NewRequest(http.MethodGet, "/about", nil)
			if tt.cookie != nil {
				req.AddCookie(tt.cookie)
			}
			rr := httptest.NewRecorder()

			h.authMiddleware(next).ServeHTTP(rr, req)
			if rr.Code != tt.wantStatus {
				t.Fatalf("status got %d want %d body=%s", rr.Code, tt.wantStatus, rr.Body.String())
			}
		})
	}
}

func TestRoutes_HealthSwaggerAndLogout(t *testing.T) {
	userRepo := &fakeUserRepoForHandler{
		byLogin: map[string]*repo.User{},
		byID:    map[int64]*repo.User{},
	}
	authSvc := service.NewAuthService(userRepo, time.Hour)
	h := NewHandler(authSvc, service.NewManagementService(nil, nil), "session", time.Hour, zerolog.Nop())
	routes := h.Routes()

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{name: "health", method: http.MethodGet, path: "/health", wantStatus: http.StatusOK},
		{name: "swagger yaml", method: http.MethodGet, path: "/swagger.yaml", wantStatus: http.StatusOK},
		{name: "swagger ui", method: http.MethodGet, path: "/swagger", wantStatus: http.StatusOK},
		{name: "logout", method: http.MethodPost, path: "/logout", wantStatus: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rr := httptest.NewRecorder()
			routes.ServeHTTP(rr, req)
			if rr.Code != tt.wantStatus {
				t.Fatalf("status got %d want %d body=%s", rr.Code, tt.wantStatus, rr.Body.String())
			}
		})
	}
}

func TestHandleAbout_UnauthorizedWithoutMiddlewareContext(t *testing.T) {
	h := &Handler{logger: zerolog.Nop()}
	req := httptest.NewRequest(http.MethodGet, "/about", nil)
	rr := httptest.NewRecorder()
	h.handleAbout(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rr.Code)
	}
}

func TestHandleHealthResponseShape(t *testing.T) {
	h := &Handler{logger: zerolog.Nop()}
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	h.handleHealth(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var payload map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &payload); err != nil {
		t.Fatalf("json decode: %v", err)
	}
	if payload["status"] != "ok" {
		t.Fatalf("unexpected payload: %+v", payload)
	}
}
