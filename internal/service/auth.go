package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sync"
	"time"

	"my-diplom/internal/repo"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthorized       = errors.New("unauthorized")
)

type session struct {
	UserID    int64
	ExpiresAt time.Time
}

type AuthService struct {
	users      repo.UserRepository
	sessionTTL time.Duration

	mu       sync.RWMutex
	sessions map[string]session
}

type RegisterInput struct {
	Name       string
	Surname    string
	Patronymic string
	Login      string
	Password   string
	Phone      string
}

func NewAuthService(users repo.UserRepository, sessionTTL time.Duration) *AuthService {
	return &AuthService{
		users:      users,
		sessionTTL: sessionTTL,
		sessions:   make(map[string]session),
	}
}

func (s *AuthService) Register(ctx context.Context, in RegisterInput) (*repo.User, error) {
	user := &repo.User{
		Name:       in.Name,
		Surname:    in.Surname,
		Patronymic: in.Patronymic,
		Login:      in.Login,
		Password:   HashPassword(in.Password),
		IsAdmin:    false,
		Phone:      in.Phone,
	}

	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) Login(ctx context.Context, login, password string) (string, *repo.User, error) {
	user, err := s.users.GetByLogin(ctx, login)
	if err != nil {
		return "", nil, ErrInvalidCredentials
	}

	if user.Password != HashPassword(password) {
		return "", nil, ErrInvalidCredentials
	}

	token, err := generateToken()
	if err != nil {
		return "", nil, err
	}

	s.mu.Lock()
	s.sessions[token] = session{
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(s.sessionTTL),
	}
	s.mu.Unlock()

	return token, user, nil
}

func (s *AuthService) Logout(token string) {
	s.mu.Lock()
	delete(s.sessions, token)
	s.mu.Unlock()
}

func (s *AuthService) Authenticate(ctx context.Context, token string) (*repo.User, error) {
	s.mu.RLock()
	sess, ok := s.sessions[token]
	s.mu.RUnlock()
	if !ok {
		return nil, ErrUnauthorized
	}

	if time.Now().After(sess.ExpiresAt) {
		s.Logout(token)
		return nil, ErrUnauthorized
	}

	user, err := s.users.GetByID(ctx, sess.UserID)
	if err != nil {
		return nil, ErrUnauthorized
	}

	return user, nil
}

func HashPassword(password string) string {
	h := sha256.Sum256([]byte(password))
	return hex.EncodeToString(h[:])
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
