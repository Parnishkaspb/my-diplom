package repo

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestPostgresACLRepository_Methods(t *testing.T) {
	t.Run("list", func(t *testing.T) {
		tests := []struct {
			name    string
			mockFn  func(mock sqlmock.Sqlmock)
			wantLen int
			wantErr bool
		}{
			{
				name: "success",
				mockFn: func(mock sqlmock.Sqlmock) {
					mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, name, is_deleted
		FROM acl_name
		ORDER BY id
	`)).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "is_deleted"}).
						AddRow(1, "perm1", false).
						AddRow(2, "perm2", true))
				},
				wantLen: 2,
			},
			{
				name: "db error",
				mockFn: func(mock sqlmock.Sqlmock) {
					mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, name, is_deleted
		FROM acl_name
		ORDER BY id
	`)).WillReturnError(errors.New("db"))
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
				r := NewPostgresACLRepository(db)
				got, err := r.List(context.Background())
				if tt.wantErr {
					if err == nil {
						t.Fatalf("expected error")
					}
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if len(got) != tt.wantLen {
					t.Fatalf("unexpected len: %d", len(got))
				}
				if err := mock.ExpectationsWereMet(); err != nil {
					t.Fatalf("expectations: %v", err)
				}
			})
		}
	})

	t.Run("create", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New: %v", err)
		}
		defer db.Close()

		mock.ExpectQuery(regexp.QuoteMeta(`
		INSERT INTO acl_name (name, is_deleted)
		VALUES ($1, FALSE)
		RETURNING id, name, is_deleted
	`)).
			WithArgs("perm").
			WillReturnRows(sqlmock.NewRows([]string{"id", "name", "is_deleted"}).AddRow(7, "perm", false))

		r := NewPostgresACLRepository(db)
		acl, err := r.Create(context.Background(), "perm")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if acl.ID != 7 || acl.Name != "perm" {
			t.Fatalf("unexpected acl: %+v", acl)
		}
	})

	t.Run("soft delete", func(t *testing.T) {
		tests := []struct {
			name    string
			mockFn  func(mock sqlmock.Sqlmock)
			wantErr error
		}{
			{
				name: "success",
				mockFn: func(mock sqlmock.Sqlmock) {
					mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE acl_name
		SET is_deleted = TRUE
		WHERE id = $1 AND is_deleted = FALSE
	`)).
						WithArgs(int64(1)).
						WillReturnResult(sqlmock.NewResult(0, 1))
				},
			},
			{
				name: "not found",
				mockFn: func(mock sqlmock.Sqlmock) {
					mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE acl_name
		SET is_deleted = TRUE
		WHERE id = $1 AND is_deleted = FALSE
	`)).
						WithArgs(int64(1)).
						WillReturnResult(sqlmock.NewResult(0, 0))
				},
				wantErr: ErrACLNameNotFound,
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
				r := NewPostgresACLRepository(db)
				err = r.SoftDelete(context.Background(), 1)
				if tt.wantErr != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Fatalf("expected %v got %v", tt.wantErr, err)
					}
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			})
		}
	})

	t.Run("has permission", func(t *testing.T) {
		tests := []struct {
			name     string
			result   bool
			queryErr error
		}{
			{name: "true", result: true},
			{name: "false", result: false},
			{name: "db error", queryErr: errors.New("db")},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				db, mock, err := sqlmock.New()
				if err != nil {
					t.Fatalf("sqlmock.New: %v", err)
				}
				defer db.Close()

				q := regexp.QuoteMeta(`
		SELECT EXISTS (
			SELECT 1
			FROM users_permissions up
			JOIN acl_name an ON an.id = up.acl_name_id
			WHERE up.user_id = $1
			  AND an.name = $2
			  AND an.is_deleted = FALSE
		)
	`)
				exp := mock.ExpectQuery(q).WithArgs(int64(3), "perm")
				if tt.queryErr != nil {
					exp.WillReturnError(tt.queryErr)
				} else {
					exp.WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(tt.result))
				}

				r := NewPostgresACLRepository(db)
				ok, err := r.UserHasPermission(context.Background(), 3, "perm")
				if tt.queryErr != nil {
					if err == nil {
						t.Fatalf("expected error")
					}
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if ok != tt.result {
					t.Fatalf("unexpected result: %v", ok)
				}
			})
		}
	})
}

func TestPostgresNurseryRepository_Methods(t *testing.T) {
	t.Run("create and get by id", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New: %v", err)
		}
		defer db.Close()

		now := time.Now()
		mock.ExpectQuery(regexp.QuoteMeta(`
		INSERT INTO nursery (name, description, user_id, is_confirmed, start_invest, created_at, updated_at)
		VALUES ($1, $2, $3, FALSE, FALSE, NOW(), NOW())
		RETURNING id, is_confirmed, start_invest, created_at, updated_at, confirmed_at, deleted_at
	`)).
			WithArgs("name", "desc", int64(1)).
			WillReturnRows(sqlmock.NewRows([]string{"id", "is_confirmed", "start_invest", "created_at", "updated_at", "confirmed_at", "deleted_at"}).
				AddRow(2, false, false, now, now, nil, nil))

		mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, name, description, user_id, is_confirmed, start_invest, created_at, updated_at, deleted_at, confirmed_at
		FROM nursery
		WHERE id = $1
		  AND deleted_at IS NULL
	`)).
			WithArgs(int64(2)).
			WillReturnRows(sqlmock.NewRows([]string{"id", "name", "description", "user_id", "is_confirmed", "start_invest", "created_at", "updated_at", "deleted_at", "confirmed_at"}).
				AddRow(2, "name", "desc", 1, true, false, now, now, nil, now))

		r := NewPostgresNurseryRepository(db)
		n := &Nursery{Name: "name", Description: "desc", UserID: 1}
		if err := r.Create(context.Background(), n); err != nil {
			t.Fatalf("create error: %v", err)
		}
		if n.ID != 2 {
			t.Fatalf("unexpected id: %d", n.ID)
		}

		got, err := r.GetByID(context.Background(), 2)
		if err != nil {
			t.Fatalf("get error: %v", err)
		}
		if got.ID != 2 || !got.IsConfirmed {
			t.Fatalf("unexpected nursery: %+v", got)
		}
	})

	t.Run("get by id not found", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, name, description, user_id, is_confirmed, start_invest, created_at, updated_at, deleted_at, confirmed_at
		FROM nursery
		WHERE id = $1
		  AND deleted_at IS NULL
	`)).WithArgs(int64(77)).WillReturnError(sql.ErrNoRows)

		r := NewPostgresNurseryRepository(db)
		_, err := r.GetByID(context.Background(), 77)
		if !errors.Is(err, ErrNurseryNotFound) {
			t.Fatalf("expected ErrNurseryNotFound, got %v", err)
		}
	})

	t.Run("confirm start stop map not found", func(t *testing.T) {
		tests := []struct {
			name string
			call func(r *PostgresNurseryRepository) error
		}{
			{name: "confirm", call: func(r *PostgresNurseryRepository) error { return r.Confirm(context.Background(), 1, time.Now()) }},
			{name: "start", call: func(r *PostgresNurseryRepository) error { return r.StartInvest(context.Background(), 1, time.Now()) }},
			{name: "stop", call: func(r *PostgresNurseryRepository) error { return r.StopInvest(context.Background(), 1, time.Now()) }},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				db, mock, _ := sqlmock.New()
				defer db.Close()
				queryMap := map[string]string{
					"confirm": `
		UPDATE nursery
		SET is_confirmed = TRUE,
		    confirmed_at = $2,
		    updated_at = $2
		WHERE id = $1
		  AND deleted_at IS NULL
	`,
					"start": `
		UPDATE nursery
		SET start_invest = TRUE,
		    updated_at = $2
		WHERE id = $1
		  AND deleted_at IS NULL
	`,
					"stop": `
		UPDATE nursery
		SET start_invest = FALSE,
		    updated_at = $2
		WHERE id = $1
		  AND deleted_at IS NULL
	`,
				}
				mock.ExpectExec(regexp.QuoteMeta(queryMap[tt.name])).
					WithArgs(int64(1), sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(0, 0))

				r := NewPostgresNurseryRepository(db)
				err := tt.call(r)
				if !errors.Is(err, ErrNurseryNotFound) {
					t.Fatalf("expected ErrNurseryNotFound, got %v", err)
				}
			})
		}
	})

	t.Run("percent methods", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()

		mock.ExpectQuery(regexp.QuoteMeta(`
		INSERT INTO nursery_percent (nursery_id, percent, months, deleted)
		VALUES ($1, $2, $3, FALSE)
		RETURNING id, nursery_id, percent, months, deleted
	`)).
			WithArgs(int64(1), 12, 4).
			WillReturnRows(sqlmock.NewRows([]string{"id", "nursery_id", "percent", "months", "deleted"}).AddRow(3, 1, 12, 4, false))

		mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, nursery_id, percent, months, deleted
		FROM nursery_percent
		WHERE id = $1
		  AND nursery_id = $2
		  AND deleted = FALSE
	`)).
			WithArgs(int64(3), int64(1)).
			WillReturnRows(sqlmock.NewRows([]string{"id", "nursery_id", "percent", "months", "deleted"}).AddRow(3, 1, 12, 4, false))

		r := NewPostgresNurseryRepository(db)
		p := &NurseryPercent{NurseryID: 1, Percent: 12, Months: 4}
		if err := r.CreatePercent(context.Background(), p); err != nil {
			t.Fatalf("create percent error: %v", err)
		}
		got, err := r.GetPercentByID(context.Background(), 1, 3)
		if err != nil {
			t.Fatalf("get percent error: %v", err)
		}
		if got.ID != 3 {
			t.Fatalf("unexpected percent: %+v", got)
		}
	})

	t.Run("get percent not found", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, nursery_id, percent, months, deleted
		FROM nursery_percent
		WHERE id = $1
		  AND nursery_id = $2
		  AND deleted = FALSE
	`)).
			WithArgs(int64(7), int64(1)).
			WillReturnError(sql.ErrNoRows)
		r := NewPostgresNurseryRepository(db)
		_, err := r.GetPercentByID(context.Background(), 1, 7)
		if !errors.Is(err, ErrNurseryPercentNotFound) {
			t.Fatalf("expected ErrNurseryPercentNotFound, got %v", err)
		}
	})

	t.Run("insestition methods", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		start := time.Date(2026, 4, 23, 0, 0, 0, 0, time.UTC)
		end := start.AddDate(0, 1, 0)

		mock.ExpectQuery(regexp.QuoteMeta(`
		INSERT INTO nursery_insestition (
			nursery_id,
			user_id,
			percent_id,
			money_start,
			money_end,
			start_investition,
			end_investition,
			is_confirmed
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, nursery_id, user_id, percent_id, money_start, money_end, start_investition, end_investition, is_confirmed
	`)).
			WithArgs(int64(1), int64(2), int64(3), uint64(100), uint64(110), start, end, false).
			WillReturnRows(sqlmock.NewRows([]string{"id", "nursery_id", "user_id", "percent_id", "money_start", "money_end", "start_investition", "end_investition", "is_confirmed"}).
				AddRow(8, 1, 2, 3, 100, 110, start, end, false))

		mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, nursery_id, user_id, percent_id, money_start, money_end, start_investition, end_investition, is_confirmed
		FROM nursery_insestition
		WHERE id = $1
		  AND nursery_id = $2
	`)).
			WithArgs(int64(8), int64(1)).
			WillReturnRows(sqlmock.NewRows([]string{"id", "nursery_id", "user_id", "percent_id", "money_start", "money_end", "start_investition", "end_investition", "is_confirmed"}).
				AddRow(8, 1, 2, 3, 100, 110, start, end, false))

		mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE nursery_insestition
		SET is_confirmed = TRUE
		WHERE id = $1
		  AND nursery_id = $2
	`)).
			WithArgs(int64(8), int64(1)).
			WillReturnResult(sqlmock.NewResult(0, 1))

		mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE nursery_insestition
		SET end_investition = $3,
		    money_end = money_start
		WHERE id = $1
		  AND nursery_id = $2
	`)).
			WithArgs(int64(8), int64(1), sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(0, 1))

		r := NewPostgresNurseryRepository(db)
		item := &NurseryInsestition{
			NurseryID:        1,
			UserID:           2,
			PercentID:        3,
			MoneyStart:       100,
			MoneyEnd:         110,
			StartInvestition: start,
			EndInvestition:   end,
			IsConfirmed:      false,
		}
		if err := r.CreateInsestition(context.Background(), item); err != nil {
			t.Fatalf("create insestition error: %v", err)
		}
		got, err := r.GetInsestitionByID(context.Background(), 1, 8)
		if err != nil {
			t.Fatalf("get insestition error: %v", err)
		}
		if got.ID != 8 {
			t.Fatalf("unexpected insestition: %+v", got)
		}
		if err := r.ConfirmInsestition(context.Background(), 1, 8); err != nil {
			t.Fatalf("confirm insestition error: %v", err)
		}
		if err := r.EarlyFinishInsestition(context.Background(), 1, 8, time.Now()); err != nil {
			t.Fatalf("early finish error: %v", err)
		}
	})

	t.Run("insestition not found mappings", func(t *testing.T) {
		tests := []struct {
			name string
			call func(r *PostgresNurseryRepository) error
			mock func(mock sqlmock.Sqlmock)
		}{
			{
				name: "get",
				call: func(r *PostgresNurseryRepository) error {
					_, err := r.GetInsestitionByID(context.Background(), 1, 1)
					return err
				},
				mock: func(mock sqlmock.Sqlmock) {
					mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, nursery_id, user_id, percent_id, money_start, money_end, start_investition, end_investition, is_confirmed
		FROM nursery_insestition
		WHERE id = $1
		  AND nursery_id = $2
	`)).
						WithArgs(int64(1), int64(1)).
						WillReturnError(sql.ErrNoRows)
				},
			},
			{
				name: "confirm",
				call: func(r *PostgresNurseryRepository) error {
					return r.ConfirmInsestition(context.Background(), 1, 1)
				},
				mock: func(mock sqlmock.Sqlmock) {
					mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE nursery_insestition
		SET is_confirmed = TRUE
		WHERE id = $1
		  AND nursery_id = $2
	`)).
						WithArgs(int64(1), int64(1)).
						WillReturnResult(sqlmock.NewResult(0, 0))
				},
			},
			{
				name: "early finish",
				call: func(r *PostgresNurseryRepository) error {
					return r.EarlyFinishInsestition(context.Background(), 1, 1, time.Now())
				},
				mock: func(mock sqlmock.Sqlmock) {
					mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE nursery_insestition
		SET end_investition = $3,
		    money_end = money_start
		WHERE id = $1
		  AND nursery_id = $2
	`)).
						WithArgs(int64(1), int64(1), sqlmock.AnyArg()).
						WillReturnResult(sqlmock.NewResult(0, 0))
				},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				db, mock, _ := sqlmock.New()
				defer db.Close()
				tt.mock(mock)
				r := NewPostgresNurseryRepository(db)
				err := tt.call(r)
				if !errors.Is(err, ErrInsestitionNotFound) {
					t.Fatalf("expected ErrInsestitionNotFound, got %v", err)
				}
			})
		}
	})

	t.Run("list insestitions filter query", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

		mock.ExpectQuery("SELECT id, nursery_id, user_id, percent_id, money_start, money_end, start_investition, end_investition, is_confirmed FROM nursery_insestition WHERE user_id = \\$1 AND is_confirmed = TRUE AND start_investition >= \\$2 AND start_investition <= \\$3 ORDER BY money_end DESC, id DESC").
			WithArgs(int64(1), from, to).
			WillReturnRows(sqlmock.NewRows([]string{"id", "nursery_id", "user_id", "percent_id", "money_start", "money_end", "start_investition", "end_investition", "is_confirmed"}).
				AddRow(1, 1, 1, 1, 100, 120, from, to, true))

		r := NewPostgresNurseryRepository(db)
		items, err := r.ListInsestitionsByUser(context.Background(), 1, InsestitionFilter{
			Status:   "confirmed",
			DateFrom: &from,
			DateTo:   &to,
			SortBy:   "money_end_desc",
		})
		if err != nil {
			t.Fatalf("list error: %v", err)
		}
		if len(items) != 1 || !items[0].IsConfirmed {
			t.Fatalf("unexpected list result: %+v", items)
		}
	})

	t.Run("list insestitions default sort", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()

		expectSQL := "SELECT id, nursery_id, user_id, percent_id, money_start, money_end, start_investition, end_investition, is_confirmed FROM nursery_insestition WHERE user_id = \\$1 ORDER BY id DESC, id DESC"
		mock.ExpectQuery(expectSQL).
			WithArgs(int64(1)).
			WillReturnRows(sqlmock.NewRows([]string{"id", "nursery_id", "user_id", "percent_id", "money_start", "money_end", "start_investition", "end_investition", "is_confirmed"}))

		r := NewPostgresNurseryRepository(db)
		_, err := r.ListInsestitionsByUser(context.Background(), 1, InsestitionFilter{Status: "all", SortBy: "unknown"})
		if err != nil {
			t.Fatalf("list error: %v", err)
		}
	})
}

func TestNewRepositories_Constructors(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	if NewPostgresACLRepository(db) == nil {
		t.Fatalf("expected acl repo")
	}
	if NewPostgresNurseryRepository(db) == nil {
		t.Fatalf("expected nursery repo")
	}
	if NewPostgresUserRepository(db) == nil {
		t.Fatalf("expected user repo")
	}
}

func TestListInsestitionsByUser_QueryRowsError(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id", "nursery_id", "user_id", "percent_id", "money_start", "money_end", "start_investition", "end_investition", "is_confirmed"}).
		AddRow(1, 1, 1, 1, 100, 110, time.Now(), time.Now(), false).
		RowError(0, errors.New("row error"))
	expect := strings.ReplaceAll(`
		SELECT id, nursery_id, user_id, percent_id, money_start, money_end, start_investition, end_investition, is_confirmed
		FROM nursery_insestition
		WHERE user_id = $1
	`, "\n", " ")
	expect = regexp.QuoteMeta(strings.Join(strings.Fields(expect), " "))
	mock.ExpectQuery(expect + ".*").WithArgs(int64(1)).WillReturnRows(rows)

	r := NewPostgresNurseryRepository(db)
	_, err := r.ListInsestitionsByUser(context.Background(), 1, InsestitionFilter{})
	if err == nil {
		t.Fatalf("expected row error")
	}
}
