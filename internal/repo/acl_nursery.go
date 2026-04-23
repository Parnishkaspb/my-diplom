package repo

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"
)

var (
	ErrACLNameNotFound        = errors.New("acl_name not found")
	ErrNurseryNotFound        = errors.New("nursery not found")
	ErrNurseryPercentNotFound = errors.New("nursery percent not found")
	ErrInsestitionNotFound    = errors.New("insestition not found")
)

type ACLName struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	IsDeleted bool   `json:"is_deleted"`
}

type Nursery struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	UserID      int64      `json:"user_id"`
	IsConfirmed bool       `json:"is_confirmed"`
	StartInvest bool       `json:"start_invest"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
	ConfirmedAt *time.Time `json:"confirmed_at,omitempty"`
}

type NurseryPercent struct {
	ID        int64 `json:"id"`
	NurseryID int64 `json:"nursery_id"`
	Percent   int   `json:"percent"`
	Months    int   `json:"months"`
	Deleted   bool  `json:"deleted"`
}

type NurseryInsestition struct {
	ID               int64     `json:"id"`
	NurseryID        int64     `json:"nursery_id"`
	UserID           int64     `json:"user_id"`
	PercentID        int64     `json:"percent_id"`
	MoneyStart       uint64    `json:"money_start"`
	MoneyEnd         uint64    `json:"money_end"`
	StartInvestition time.Time `json:"start_investition"`
	EndInvestition   time.Time `json:"end_investition"`
	IsConfirmed      bool      `json:"is_confirmed"`
}

type InsestitionFilter struct {
	Status   string
	DateFrom *time.Time
	DateTo   *time.Time
	SortBy   string
}

type ACLRepository interface {
	List(ctx context.Context) ([]ACLName, error)
	Create(ctx context.Context, name string) (*ACLName, error)
	SoftDelete(ctx context.Context, id int64) error
	UserHasPermission(ctx context.Context, userID int64, permissionName string) (bool, error)
}

type NurseryRepository interface {
	Create(ctx context.Context, nursery *Nursery) error
	GetByID(ctx context.Context, id int64) (*Nursery, error)
	Confirm(ctx context.Context, id int64, confirmedAt time.Time) error
	StartInvest(ctx context.Context, id int64, startedAt time.Time) error
	StopInvest(ctx context.Context, id int64, stoppedAt time.Time) error
	CreatePercent(ctx context.Context, percent *NurseryPercent) error
	GetPercentByID(ctx context.Context, nurseryID int64, percentID int64) (*NurseryPercent, error)
	CreateInsestition(ctx context.Context, ins *NurseryInsestition) error
	GetInsestitionByID(ctx context.Context, nurseryID int64, insestitionID int64) (*NurseryInsestition, error)
	ConfirmInsestition(ctx context.Context, nurseryID int64, insestitionID int64) error
	ListInsestitionsByUser(ctx context.Context, userID int64, filter InsestitionFilter) ([]NurseryInsestition, error)
	EarlyFinishInsestition(ctx context.Context, nurseryID int64, insestitionID int64, finishDate time.Time) error
}

type PostgresACLRepository struct {
	db *sql.DB
}

func NewPostgresACLRepository(db *sql.DB) *PostgresACLRepository {
	return &PostgresACLRepository{db: db}
}

func (r *PostgresACLRepository) List(ctx context.Context) ([]ACLName, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, is_deleted
		FROM acl_name
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	acls := make([]ACLName, 0)
	for rows.Next() {
		var acl ACLName
		if err := rows.Scan(&acl.ID, &acl.Name, &acl.IsDeleted); err != nil {
			return nil, err
		}
		acls = append(acls, acl)
	}

	return acls, rows.Err()
}

func (r *PostgresACLRepository) Create(ctx context.Context, name string) (*ACLName, error) {
	acl := &ACLName{}
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO acl_name (name, is_deleted)
		VALUES ($1, FALSE)
		RETURNING id, name, is_deleted
	`, name).Scan(&acl.ID, &acl.Name, &acl.IsDeleted)
	if err != nil {
		return nil, err
	}

	return acl, nil
}

func (r *PostgresACLRepository) SoftDelete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE acl_name
		SET is_deleted = TRUE
		WHERE id = $1 AND is_deleted = FALSE
	`, id)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrACLNameNotFound
	}

	return nil
}

func (r *PostgresACLRepository) UserHasPermission(ctx context.Context, userID int64, permissionName string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM users_permissions up
			JOIN acl_name an ON an.id = up.acl_name_id
			WHERE up.user_id = $1
			  AND an.name = $2
			  AND an.is_deleted = FALSE
		)
	`, userID, permissionName).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

type PostgresNurseryRepository struct {
	db *sql.DB
}

func NewPostgresNurseryRepository(db *sql.DB) *PostgresNurseryRepository {
	return &PostgresNurseryRepository{db: db}
}

func (r *PostgresNurseryRepository) Create(ctx context.Context, nursery *Nursery) error {
	query := `
		INSERT INTO nursery (name, description, user_id, is_confirmed, start_invest, created_at, updated_at)
		VALUES ($1, $2, $3, FALSE, FALSE, NOW(), NOW())
		RETURNING id, is_confirmed, start_invest, created_at, updated_at, confirmed_at, deleted_at
	`

	return r.db.QueryRowContext(ctx, query, nursery.Name, nursery.Description, nursery.UserID).Scan(
		&nursery.ID,
		&nursery.IsConfirmed,
		&nursery.StartInvest,
		&nursery.CreatedAt,
		&nursery.UpdatedAt,
		&nursery.ConfirmedAt,
		&nursery.DeletedAt,
	)
}

func (r *PostgresNurseryRepository) GetByID(ctx context.Context, id int64) (*Nursery, error) {
	nursery := &Nursery{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, description, user_id, is_confirmed, start_invest, created_at, updated_at, deleted_at, confirmed_at
		FROM nursery
		WHERE id = $1
		  AND deleted_at IS NULL
	`, id).Scan(
		&nursery.ID,
		&nursery.Name,
		&nursery.Description,
		&nursery.UserID,
		&nursery.IsConfirmed,
		&nursery.StartInvest,
		&nursery.CreatedAt,
		&nursery.UpdatedAt,
		&nursery.DeletedAt,
		&nursery.ConfirmedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNurseryNotFound
		}
		return nil, err
	}
	return nursery, nil
}

func (r *PostgresNurseryRepository) Confirm(ctx context.Context, id int64, confirmedAt time.Time) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE nursery
		SET is_confirmed = TRUE,
		    confirmed_at = $2,
		    updated_at = $2
		WHERE id = $1
		  AND deleted_at IS NULL
	`, id, confirmedAt)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNurseryNotFound
	}

	return nil
}

func (r *PostgresNurseryRepository) StartInvest(ctx context.Context, id int64, startedAt time.Time) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE nursery
		SET start_invest = TRUE,
		    updated_at = $2
		WHERE id = $1
		  AND deleted_at IS NULL
	`, id, startedAt)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNurseryNotFound
	}
	return nil
}

func (r *PostgresNurseryRepository) StopInvest(ctx context.Context, id int64, stoppedAt time.Time) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE nursery
		SET start_invest = FALSE,
		    updated_at = $2
		WHERE id = $1
		  AND deleted_at IS NULL
	`, id, stoppedAt)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNurseryNotFound
	}
	return nil
}

func (r *PostgresNurseryRepository) CreatePercent(ctx context.Context, percent *NurseryPercent) error {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO nursery_percent (nursery_id, percent, months, deleted)
		VALUES ($1, $2, $3, FALSE)
		RETURNING id, nursery_id, percent, months, deleted
	`, percent.NurseryID, percent.Percent, percent.Months).Scan(
		&percent.ID,
		&percent.NurseryID,
		&percent.Percent,
		&percent.Months,
		&percent.Deleted,
	)
}

func (r *PostgresNurseryRepository) GetPercentByID(ctx context.Context, nurseryID int64, percentID int64) (*NurseryPercent, error) {
	item := &NurseryPercent{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, nursery_id, percent, months, deleted
		FROM nursery_percent
		WHERE id = $1
		  AND nursery_id = $2
		  AND deleted = FALSE
	`, percentID, nurseryID).Scan(
		&item.ID,
		&item.NurseryID,
		&item.Percent,
		&item.Months,
		&item.Deleted,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNurseryPercentNotFound
		}
		return nil, err
	}
	return item, nil
}

func (r *PostgresNurseryRepository) CreateInsestition(ctx context.Context, ins *NurseryInsestition) error {
	return r.db.QueryRowContext(ctx, `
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
	`, ins.NurseryID, ins.UserID, ins.PercentID, ins.MoneyStart, ins.MoneyEnd, ins.StartInvestition, ins.EndInvestition, ins.IsConfirmed).Scan(
		&ins.ID,
		&ins.NurseryID,
		&ins.UserID,
		&ins.PercentID,
		&ins.MoneyStart,
		&ins.MoneyEnd,
		&ins.StartInvestition,
		&ins.EndInvestition,
		&ins.IsConfirmed,
	)
}

func (r *PostgresNurseryRepository) GetInsestitionByID(ctx context.Context, nurseryID int64, insestitionID int64) (*NurseryInsestition, error) {
	item := &NurseryInsestition{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, nursery_id, user_id, percent_id, money_start, money_end, start_investition, end_investition, is_confirmed
		FROM nursery_insestition
		WHERE id = $1
		  AND nursery_id = $2
	`, insestitionID, nurseryID).Scan(
		&item.ID,
		&item.NurseryID,
		&item.UserID,
		&item.PercentID,
		&item.MoneyStart,
		&item.MoneyEnd,
		&item.StartInvestition,
		&item.EndInvestition,
		&item.IsConfirmed,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInsestitionNotFound
		}
		return nil, err
	}
	return item, nil
}

func (r *PostgresNurseryRepository) ConfirmInsestition(ctx context.Context, nurseryID int64, insestitionID int64) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE nursery_insestition
		SET is_confirmed = TRUE
		WHERE id = $1
		  AND nursery_id = $2
	`, insestitionID, nurseryID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrInsestitionNotFound
	}
	return nil
}

func (r *PostgresNurseryRepository) ListInsestitionsByUser(ctx context.Context, userID int64, filter InsestitionFilter) ([]NurseryInsestition, error) {
	sortExpr := "id DESC"
	switch filter.SortBy {
	case "money_start_asc":
		sortExpr = "money_start ASC"
	case "money_start_desc":
		sortExpr = "money_start DESC"
	case "money_end_asc":
		sortExpr = "money_end ASC"
	case "money_end_desc":
		sortExpr = "money_end DESC"
	}

	query := `
		SELECT id, nursery_id, user_id, percent_id, money_start, money_end, start_investition, end_investition, is_confirmed
		FROM nursery_insestition
		WHERE user_id = $1
	`
	args := []any{userID}
	argPos := 2

	switch filter.Status {
	case "confirmed":
		query += " AND is_confirmed = TRUE"
	case "rejected":
		query += " AND is_confirmed = FALSE"
	}

	if filter.DateFrom != nil {
		query += " AND start_investition >= $" + strconv.Itoa(argPos)
		args = append(args, *filter.DateFrom)
		argPos++
	}
	if filter.DateTo != nil {
		query += " AND start_investition <= $" + strconv.Itoa(argPos)
		args = append(args, *filter.DateTo)
		argPos++
	}

	query += " ORDER BY " + sortExpr + ", id DESC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]NurseryInsestition, 0)
	for rows.Next() {
		var item NurseryInsestition
		if err := rows.Scan(
			&item.ID,
			&item.NurseryID,
			&item.UserID,
			&item.PercentID,
			&item.MoneyStart,
			&item.MoneyEnd,
			&item.StartInvestition,
			&item.EndInvestition,
			&item.IsConfirmed,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *PostgresNurseryRepository) EarlyFinishInsestition(ctx context.Context, nurseryID int64, insestitionID int64, finishDate time.Time) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE nursery_insestition
		SET end_investition = $3,
		    money_end = money_start
		WHERE id = $1
		  AND nursery_id = $2
	`, insestitionID, nurseryID, finishDate)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrInsestitionNotFound
	}
	return nil
}
