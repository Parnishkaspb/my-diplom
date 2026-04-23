package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"my-diplom/internal/repo"
)

type fakeUserRepo struct {
	createFn     func(ctx context.Context, user *repo.User) error
	getByLoginFn func(ctx context.Context, login string) (*repo.User, error)
	getByIDFn    func(ctx context.Context, id int64) (*repo.User, error)
}

func (f *fakeUserRepo) Create(ctx context.Context, user *repo.User) error {
	if f.createFn != nil {
		return f.createFn(ctx, user)
	}
	return nil
}

func (f *fakeUserRepo) GetByLogin(ctx context.Context, login string) (*repo.User, error) {
	if f.getByLoginFn != nil {
		return f.getByLoginFn(ctx, login)
	}
	return nil, repo.ErrUserNotFound
}

func (f *fakeUserRepo) GetByID(ctx context.Context, id int64) (*repo.User, error) {
	if f.getByIDFn != nil {
		return f.getByIDFn(ctx, id)
	}
	return nil, repo.ErrUserNotFound
}

func TestAuthService_Register(t *testing.T) {
	tests := []struct {
		name    string
		repoErr error
		wantErr bool
	}{
		{name: "success"},
		{name: "repo error", repoErr: errors.New("db"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repoMock := &fakeUserRepo{
				createFn: func(_ context.Context, user *repo.User) error {
					if user.IsAdmin {
						t.Fatalf("register must force IsAdmin=false")
					}
					if user.Password == "secret" {
						t.Fatalf("password should be hashed")
					}
					user.ID = 7
					return tt.repoErr
				},
			}

			svc := NewAuthService(repoMock, time.Hour)
			_, err := svc.Register(context.Background(), RegisterInput{Login: "u", Password: "secret"})
			if tt.wantErr && err == nil {
				t.Fatalf("expected error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestAuthService_Login_Authenticate_Logout(t *testing.T) {
	hashed := HashPassword("pass")
	repoMock := &fakeUserRepo{
		getByLoginFn: func(_ context.Context, login string) (*repo.User, error) {
			if login != "user" {
				return nil, repo.ErrUserNotFound
			}
			return &repo.User{ID: 10, Login: login, Password: hashed}, nil
		},
		getByIDFn: func(_ context.Context, id int64) (*repo.User, error) {
			if id != 10 {
				return nil, repo.ErrUserNotFound
			}
			return &repo.User{ID: id, Login: "user"}, nil
		},
	}
	svc := NewAuthService(repoMock, time.Hour)

	tests := []struct {
		name     string
		login    string
		password string
		wantErr  error
	}{
		{name: "success", login: "user", password: "pass"},
		{name: "wrong password", login: "user", password: "bad", wantErr: ErrInvalidCredentials},
		{name: "unknown user", login: "nope", password: "pass", wantErr: ErrInvalidCredentials},
	}

	var okToken string
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, _, err := svc.Login(context.Background(), tt.login, tt.password)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if token == "" {
				t.Fatalf("expected token")
			}
			okToken = token
		})
	}

	if okToken == "" {
		t.Fatalf("token not generated")
	}

	if _, err := svc.Authenticate(context.Background(), okToken); err != nil {
		t.Fatalf("authenticate should pass: %v", err)
	}

	svc.Logout(okToken)
	if _, err := svc.Authenticate(context.Background(), okToken); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("expected unauthorized after logout, got %v", err)
	}

	expiredToken := "expired"
	svc.sessions[expiredToken] = session{UserID: 10, ExpiresAt: time.Now().Add(-time.Minute)}
	if _, err := svc.Authenticate(context.Background(), expiredToken); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("expected unauthorized for expired token, got %v", err)
	}
}

func TestHashPassword(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		other    string
		wantSame bool
	}{
		{name: "same input same hash", input: "abc", other: "abc", wantSame: true},
		{name: "different input different hash", input: "abc", other: "abcd", wantSame: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h1 := HashPassword(tt.input)
			h2 := HashPassword(tt.other)
			if (h1 == h2) != tt.wantSame {
				t.Fatalf("unexpected hash compare: %s vs %s", h1, h2)
			}
			if len(h1) != 64 {
				t.Fatalf("sha256 hex must be 64 chars, got %d", len(h1))
			}
		})
	}
}
