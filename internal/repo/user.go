package repo

import (
	"context"
	"database/sql"
	"errors"
)

var ErrUserNotFound = errors.New("user not found")

type User struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Surname    string `json:"surname"`
	Patronymic string `json:"patronymic"`
	Login      string `json:"login"`
	Password   string `json:"-"`
	IsAdmin    bool   `json:"is_admin"`
	Phone      string `json:"phone"`
}

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByLogin(ctx context.Context, login string) (*User, error)
	GetByID(ctx context.Context, id int64) (*User, error)
}

type PostgresUserRepository struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) Create(ctx context.Context, user *User) error {
	query := `
		INSERT INTO users (name, surname, patronymic, login, password, is_admin, phone)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`

	return r.db.QueryRowContext(
		ctx,
		query,
		user.Name,
		user.Surname,
		user.Patronymic,
		user.Login,
		user.Password,
		user.IsAdmin,
		user.Phone,
	).Scan(&user.ID)
}

func (r *PostgresUserRepository) GetByLogin(ctx context.Context, login string) (*User, error) {
	query := `
		SELECT id, name, surname, patronymic, login, password, is_admin, phone
		FROM users
		WHERE login = $1
	`

	user := &User{}
	err := r.db.QueryRowContext(ctx, query, login).Scan(
		&user.ID,
		&user.Name,
		&user.Surname,
		&user.Patronymic,
		&user.Login,
		&user.Password,
		&user.IsAdmin,
		&user.Phone,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return user, nil
}

func (r *PostgresUserRepository) GetByID(ctx context.Context, id int64) (*User, error) {
	query := `
		SELECT id, name, surname, patronymic, login, password, is_admin, phone
		FROM users
		WHERE id = $1
	`

	user := &User{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Name,
		&user.Surname,
		&user.Patronymic,
		&user.Login,
		&user.Password,
		&user.IsAdmin,
		&user.Phone,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return user, nil
}
