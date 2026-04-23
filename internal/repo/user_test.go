package repo

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestPostgresUserRepository_Create(t *testing.T) {
	tests := []struct {
		name    string
		mockFn  func(mock sqlmock.Sqlmock)
		wantErr bool
	}{
		{
			name: "success",
			mockFn: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(`
		INSERT INTO users (name, surname, patronymic, login, password, is_admin, phone)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`)).
					WithArgs("n", "s", "p", "login", "hash", false, "+100").
					WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(5))
			},
		},
		{
			name: "db error",
			mockFn: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(`
		INSERT INTO users (name, surname, patronymic, login, password, is_admin, phone)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`)).
					WithArgs("n", "s", "p", "login", "hash", false, "+100").
					WillReturnError(errors.New("db"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("sqlmock.New: %v", err)
			}
			defer db.Close()

			tt.mockFn(mock)
			repo := NewPostgresUserRepository(db)
			user := &User{
				Name:       "n",
				Surname:    "s",
				Patronymic: "p",
				Login:      "login",
				Password:   "hash",
				IsAdmin:    false,
				Phone:      "+100",
			}

			err = repo.Create(context.Background(), user)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if user.ID != 5 {
				t.Fatalf("unexpected id: %d", user.ID)
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("expectations: %v", err)
			}
		})
	}
}

func TestPostgresUserRepository_GetByLogin(t *testing.T) {
	tests := []struct {
		name    string
		login   string
		mockFn  func(mock sqlmock.Sqlmock)
		wantErr error
	}{
		{
			name:  "success",
			login: "user",
			mockFn: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, name, surname, patronymic, login, password, is_admin, phone
		FROM users
		WHERE login = $1
	`)).
					WithArgs("user").
					WillReturnRows(sqlmock.NewRows([]string{"id", "name", "surname", "patronymic", "login", "password", "is_admin", "phone"}).
						AddRow(1, "n", "s", "p", "user", "hash", true, "+7000"))
			},
		},
		{
			name:  "not found",
			login: "miss",
			mockFn: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, name, surname, patronymic, login, password, is_admin, phone
		FROM users
		WHERE login = $1
	`)).
					WithArgs("miss").
					WillReturnError(sql.ErrNoRows)
			},
			wantErr: ErrUserNotFound,
		},
		{
			name:  "db error",
			login: "x",
			mockFn: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, name, surname, patronymic, login, password, is_admin, phone
		FROM users
		WHERE login = $1
	`)).
					WithArgs("x").
					WillReturnError(errors.New("db"))
			},
			wantErr: errors.New("db"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("sqlmock.New: %v", err)
			}
			defer db.Close()

			tt.mockFn(mock)
			repo := NewPostgresUserRepository(db)
			user, err := repo.GetByLogin(context.Background(), tt.login)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) && err.Error() != tt.wantErr.Error() {
					t.Fatalf("expected %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if user.Login != "user" || user.ID != 1 {
				t.Fatalf("unexpected user: %+v", user)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("expectations: %v", err)
			}
		})
	}
}

func TestPostgresUserRepository_GetByID(t *testing.T) {
	tests := []struct {
		name    string
		id      int64
		mockFn  func(mock sqlmock.Sqlmock)
		wantErr error
	}{
		{
			name: "success",
			id:   10,
			mockFn: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, name, surname, patronymic, login, password, is_admin, phone
		FROM users
		WHERE id = $1
	`)).
					WithArgs(int64(10)).
					WillReturnRows(sqlmock.NewRows([]string{"id", "name", "surname", "patronymic", "login", "password", "is_admin", "phone"}).
						AddRow(10, "n", "s", "p", "u", "h", false, "1"))
			},
		},
		{
			name: "not found",
			id:   11,
			mockFn: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, name, surname, patronymic, login, password, is_admin, phone
		FROM users
		WHERE id = $1
	`)).
					WithArgs(int64(11)).
					WillReturnError(sql.ErrNoRows)
			},
			wantErr: ErrUserNotFound,
		},
		{
			name: "db error",
			id:   12,
			mockFn: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, name, surname, patronymic, login, password, is_admin, phone
		FROM users
		WHERE id = $1
	`)).
					WithArgs(int64(12)).
					WillReturnError(errors.New("db"))
			},
			wantErr: errors.New("db"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("sqlmock.New: %v", err)
			}
			defer db.Close()

			tt.mockFn(mock)
			repo := NewPostgresUserRepository(db)
			user, err := repo.GetByID(context.Background(), tt.id)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) && err.Error() != tt.wantErr.Error() {
					t.Fatalf("expected %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if user.ID != tt.id {
				t.Fatalf("unexpected user id: %d", user.ID)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("expectations: %v", err)
			}
		})
	}
}
