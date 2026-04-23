package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"my-diplom/internal/repo"
)

type fakeACLRepo struct {
	listFn              func(ctx context.Context) ([]repo.ACLName, error)
	createFn            func(ctx context.Context, name string) (*repo.ACLName, error)
	softDeleteFn        func(ctx context.Context, id int64) error
	userHasPermissionFn func(ctx context.Context, userID int64, permissionName string) (bool, error)
}

func (f *fakeACLRepo) List(ctx context.Context) ([]repo.ACLName, error) {
	if f.listFn != nil {
		return f.listFn(ctx)
	}
	return nil, nil
}

func (f *fakeACLRepo) Create(ctx context.Context, name string) (*repo.ACLName, error) {
	if f.createFn != nil {
		return f.createFn(ctx, name)
	}
	return &repo.ACLName{ID: 1, Name: name}, nil
}

func (f *fakeACLRepo) SoftDelete(ctx context.Context, id int64) error {
	if f.softDeleteFn != nil {
		return f.softDeleteFn(ctx, id)
	}
	return nil
}

func (f *fakeACLRepo) UserHasPermission(ctx context.Context, userID int64, permissionName string) (bool, error) {
	if f.userHasPermissionFn != nil {
		return f.userHasPermissionFn(ctx, userID, permissionName)
	}
	return false, nil
}

type fakeNurseryRepo struct {
	createFn               func(ctx context.Context, nursery *repo.Nursery) error
	getByIDFn              func(ctx context.Context, id int64) (*repo.Nursery, error)
	confirmFn              func(ctx context.Context, id int64, confirmedAt time.Time) error
	startInvestFn          func(ctx context.Context, id int64, startedAt time.Time) error
	stopInvestFn           func(ctx context.Context, id int64, stoppedAt time.Time) error
	createPercentFn        func(ctx context.Context, p *repo.NurseryPercent) error
	getPercentByIDFn       func(ctx context.Context, nurseryID int64, percentID int64) (*repo.NurseryPercent, error)
	createInsestitionFn    func(ctx context.Context, ins *repo.NurseryInsestition) error
	getInsestitionByIDFn   func(ctx context.Context, nurseryID int64, insestitionID int64) (*repo.NurseryInsestition, error)
	confirmInsestitionFn   func(ctx context.Context, nurseryID int64, insestitionID int64) error
	listInsestitionsByUser func(ctx context.Context, userID int64, filter repo.InsestitionFilter) ([]repo.NurseryInsestition, error)
	earlyFinishFn          func(ctx context.Context, nurseryID int64, insestitionID int64, finishDate time.Time) error
}

func (f *fakeNurseryRepo) Create(ctx context.Context, nursery *repo.Nursery) error {
	if f.createFn != nil {
		return f.createFn(ctx, nursery)
	}
	return nil
}
func (f *fakeNurseryRepo) GetByID(ctx context.Context, id int64) (*repo.Nursery, error) {
	if f.getByIDFn != nil {
		return f.getByIDFn(ctx, id)
	}
	return nil, repo.ErrNurseryNotFound
}
func (f *fakeNurseryRepo) Confirm(ctx context.Context, id int64, confirmedAt time.Time) error {
	if f.confirmFn != nil {
		return f.confirmFn(ctx, id, confirmedAt)
	}
	return nil
}
func (f *fakeNurseryRepo) StartInvest(ctx context.Context, id int64, startedAt time.Time) error {
	if f.startInvestFn != nil {
		return f.startInvestFn(ctx, id, startedAt)
	}
	return nil
}
func (f *fakeNurseryRepo) StopInvest(ctx context.Context, id int64, stoppedAt time.Time) error {
	if f.stopInvestFn != nil {
		return f.stopInvestFn(ctx, id, stoppedAt)
	}
	return nil
}
func (f *fakeNurseryRepo) CreatePercent(ctx context.Context, p *repo.NurseryPercent) error {
	if f.createPercentFn != nil {
		return f.createPercentFn(ctx, p)
	}
	return nil
}
func (f *fakeNurseryRepo) GetPercentByID(ctx context.Context, nurseryID int64, percentID int64) (*repo.NurseryPercent, error) {
	if f.getPercentByIDFn != nil {
		return f.getPercentByIDFn(ctx, nurseryID, percentID)
	}
	return nil, repo.ErrNurseryPercentNotFound
}
func (f *fakeNurseryRepo) CreateInsestition(ctx context.Context, ins *repo.NurseryInsestition) error {
	if f.createInsestitionFn != nil {
		return f.createInsestitionFn(ctx, ins)
	}
	return nil
}
func (f *fakeNurseryRepo) GetInsestitionByID(ctx context.Context, nurseryID int64, insestitionID int64) (*repo.NurseryInsestition, error) {
	if f.getInsestitionByIDFn != nil {
		return f.getInsestitionByIDFn(ctx, nurseryID, insestitionID)
	}
	return nil, repo.ErrInsestitionNotFound
}
func (f *fakeNurseryRepo) ConfirmInsestition(ctx context.Context, nurseryID int64, insestitionID int64) error {
	if f.confirmInsestitionFn != nil {
		return f.confirmInsestitionFn(ctx, nurseryID, insestitionID)
	}
	return nil
}
func (f *fakeNurseryRepo) ListInsestitionsByUser(ctx context.Context, userID int64, filter repo.InsestitionFilter) ([]repo.NurseryInsestition, error) {
	if f.listInsestitionsByUser != nil {
		return f.listInsestitionsByUser(ctx, userID, filter)
	}
	return []repo.NurseryInsestition{}, nil
}
func (f *fakeNurseryRepo) EarlyFinishInsestition(ctx context.Context, nurseryID int64, insestitionID int64, finishDate time.Time) error {
	if f.earlyFinishFn != nil {
		return f.earlyFinishFn(ctx, nurseryID, insestitionID, finishDate)
	}
	return nil
}

func TestManagementService_StartInvest(t *testing.T) {
	tests := []struct {
		name     string
		nursery  *repo.Nursery
		user     *repo.User
		hasACL   bool
		wantErr  error
		wantCall bool
	}{
		{name: "not confirmed", nursery: &repo.Nursery{ID: 1, UserID: 1, IsConfirmed: false}, user: &repo.User{ID: 1}, wantErr: ErrNurseryNotConfirmed},
		{name: "already started", nursery: &repo.Nursery{ID: 1, UserID: 1, IsConfirmed: true, StartInvest: true}, user: &repo.User{ID: 1}, wantErr: ErrInvestAlreadyStarted},
		{name: "owner success", nursery: &repo.Nursery{ID: 1, UserID: 1, IsConfirmed: true}, user: &repo.User{ID: 1}, wantCall: true},
		{name: "non owner non admin forbidden", nursery: &repo.Nursery{ID: 1, UserID: 1, IsConfirmed: true}, user: &repo.User{ID: 2, IsAdmin: false}, wantErr: ErrForbidden},
		{name: "admin without acl forbidden", nursery: &repo.Nursery{ID: 1, UserID: 1, IsConfirmed: true}, user: &repo.User{ID: 2, IsAdmin: true}, hasACL: false, wantErr: ErrForbidden},
		{name: "admin with acl success", nursery: &repo.Nursery{ID: 1, UserID: 1, IsConfirmed: true}, user: &repo.User{ID: 2, IsAdmin: true}, hasACL: true, wantCall: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			nurseryRepo := &fakeNurseryRepo{
				getByIDFn: func(_ context.Context, id int64) (*repo.Nursery, error) {
					return tt.nursery, nil
				},
				startInvestFn: func(_ context.Context, id int64, _ time.Time) error {
					called = true
					return nil
				},
			}
			aclRepo := &fakeACLRepo{userHasPermissionFn: func(_ context.Context, _ int64, _ string) (bool, error) {
				return tt.hasACL, nil
			}}
			svc := NewManagementService(aclRepo, nurseryRepo)

			err := svc.StartInvest(context.Background(), tt.user, tt.nursery.ID)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if tt.wantCall != called {
				t.Fatalf("startInvest called=%v want=%v", called, tt.wantCall)
			}
		})
	}
}

func TestManagementService_StartInvestmentCalculation(t *testing.T) {
	nurseryRepo := &fakeNurseryRepo{}
	nurseryRepo.getByIDFn = func(_ context.Context, id int64) (*repo.Nursery, error) {
		return &repo.Nursery{ID: id, UserID: 1, IsConfirmed: true, StartInvest: true}, nil
	}
	nurseryRepo.getPercentByIDFn = func(_ context.Context, nurseryID int64, percentID int64) (*repo.NurseryPercent, error) {
		return &repo.NurseryPercent{ID: percentID, NurseryID: nurseryID, Percent: 10, Months: 2}, nil
	}
	nurseryRepo.createInsestitionFn = func(_ context.Context, ins *repo.NurseryInsestition) error {
		if ins.MoneyEnd != 110 {
			t.Fatalf("money end want 110 got %d", ins.MoneyEnd)
		}
		if !ins.EndInvestition.Equal(ins.StartInvestition.AddDate(0, 2, 0)) {
			t.Fatalf("end date calculated incorrectly")
		}
		ins.ID = 99
		return nil
	}

	svc := NewManagementService(&fakeACLRepo{}, nurseryRepo)
	start := time.Date(2026, 4, 23, 0, 0, 0, 0, time.UTC)
	item, err := svc.StartInvestment(context.Background(), &repo.User{ID: 5}, 1, 3, 100, start)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if item.ID != 99 {
		t.Fatalf("expected persisted id")
	}
}

func TestManagementService_ConfirmAndFinishInsestition(t *testing.T) {
	tests := []struct {
		name                string
		user                *repo.User
		nursery             *repo.Nursery
		ins                 *repo.NurseryInsestition
		hasACL              bool
		confirmExpectedErr  error
		earlyFinishExpected error
	}{
		{
			name:               "owner confirm and early finish success",
			user:               &repo.User{ID: 1},
			nursery:            &repo.Nursery{ID: 5, UserID: 1, IsConfirmed: true},
			ins:                &repo.NurseryInsestition{ID: 7, UserID: 1, IsConfirmed: false},
			confirmExpectedErr: nil,
		},
		{
			name:                "non owner with acl confirm success",
			user:                &repo.User{ID: 2},
			nursery:             &repo.Nursery{ID: 5, UserID: 1, IsConfirmed: true},
			ins:                 &repo.NurseryInsestition{ID: 7, UserID: 3, IsConfirmed: false},
			hasACL:              true,
			confirmExpectedErr:  nil,
			earlyFinishExpected: ErrForbidden,
		},
		{
			name:               "already confirmed",
			user:               &repo.User{ID: 1},
			nursery:            &repo.Nursery{ID: 5, UserID: 1, IsConfirmed: true},
			ins:                &repo.NurseryInsestition{ID: 7, UserID: 1, IsConfirmed: true},
			confirmExpectedErr: ErrInsestitionAlreadyConfirmed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			confirmedCalled := false
			earlyCalled := false
			nurseryRepo := &fakeNurseryRepo{
				getByIDFn: func(_ context.Context, id int64) (*repo.Nursery, error) { return tt.nursery, nil },
				getInsestitionByIDFn: func(_ context.Context, nurseryID int64, insID int64) (*repo.NurseryInsestition, error) {
					return tt.ins, nil
				},
				confirmInsestitionFn: func(_ context.Context, nurseryID int64, insID int64) error {
					confirmedCalled = true
					return nil
				},
				earlyFinishFn: func(_ context.Context, nurseryID int64, insID int64, finishDate time.Time) error {
					earlyCalled = true
					return nil
				},
			}
			aclRepo := &fakeACLRepo{userHasPermissionFn: func(_ context.Context, _ int64, _ string) (bool, error) {
				return tt.hasACL, nil
			}}
			svc := NewManagementService(aclRepo, nurseryRepo)

			err := svc.ConfirmInsestition(context.Background(), tt.user, tt.nursery.ID, tt.ins.ID)
			if tt.confirmExpectedErr != nil {
				if !errors.Is(err, tt.confirmExpectedErr) {
					t.Fatalf("confirm expected %v got %v", tt.confirmExpectedErr, err)
				}
			} else if err != nil {
				t.Fatalf("confirm unexpected err: %v", err)
			}

			if tt.confirmExpectedErr == nil && !confirmedCalled {
				t.Fatalf("confirm should call repo")
			}

			err = svc.EarlyFinishInsestition(context.Background(), tt.user, tt.nursery.ID, tt.ins.ID)
			if tt.earlyFinishExpected != nil {
				if !errors.Is(err, tt.earlyFinishExpected) {
					t.Fatalf("early finish expected %v got %v", tt.earlyFinishExpected, err)
				}
			} else if err != nil {
				t.Fatalf("early finish unexpected err: %v", err)
			}

			if tt.earlyFinishExpected == nil && !earlyCalled {
				t.Fatalf("early finish should call repo")
			}
		})
	}
}

func TestManagementService_ACLAndNurseryBasics(t *testing.T) {
	aclRepo := &fakeACLRepo{
		listFn: func(_ context.Context) ([]repo.ACLName, error) {
			return []repo.ACLName{{ID: 1, Name: "a"}}, nil
		},
		createFn: func(_ context.Context, name string) (*repo.ACLName, error) {
			return &repo.ACLName{ID: 2, Name: name}, nil
		},
		softDeleteFn: func(_ context.Context, id int64) error { return nil },
	}
	nurseryRepo := &fakeNurseryRepo{
		createFn: func(_ context.Context, n *repo.Nursery) error {
			n.ID = 10
			return nil
		},
	}
	svc := NewManagementService(aclRepo, nurseryRepo)

	acls, err := svc.ListACLNames(context.Background())
	if err != nil || len(acls) != 1 {
		t.Fatalf("list acls failed: %v, %+v", err, acls)
	}

	createdACL, err := svc.CreateACLName(context.Background(), "  perm  ")
	if err != nil || createdACL.Name != "perm" {
		t.Fatalf("create acl failed: %v, %+v", err, createdACL)
	}

	if err := svc.DeleteACLName(context.Background(), 2); err != nil {
		t.Fatalf("delete acl failed: %v", err)
	}

	nursery, err := svc.CreateNursery(context.Background(), 42, "  name  ", " desc ")
	if err != nil {
		t.Fatalf("create nursery failed: %v", err)
	}
	if nursery.ID != 10 || nursery.Name != "name" || nursery.Description != "desc" || nursery.UserID != 42 {
		t.Fatalf("unexpected nursery: %+v", nursery)
	}
}

func TestManagementService_ConfirmNursery(t *testing.T) {
	tests := []struct {
		name       string
		user       *repo.User
		hasACL     bool
		aclErr     error
		confirmErr error
		wantErr    error
	}{
		{name: "non admin forbidden", user: &repo.User{ID: 1, IsAdmin: false}, wantErr: ErrForbidden},
		{name: "admin without acl forbidden", user: &repo.User{ID: 1, IsAdmin: true}, hasACL: false, wantErr: ErrForbidden},
		{name: "acl repo error", user: &repo.User{ID: 1, IsAdmin: true}, aclErr: errors.New("db"), wantErr: errors.New("db")},
		{name: "confirm error", user: &repo.User{ID: 1, IsAdmin: true}, hasACL: true, confirmErr: errors.New("db2"), wantErr: errors.New("db2")},
		{name: "success", user: &repo.User{ID: 1, IsAdmin: true}, hasACL: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			aclRepo := &fakeACLRepo{
				userHasPermissionFn: func(_ context.Context, _ int64, _ string) (bool, error) {
					return tt.hasACL, tt.aclErr
				},
			}
			nurseryRepo := &fakeNurseryRepo{
				confirmFn: func(_ context.Context, _ int64, _ time.Time) error { return tt.confirmErr },
			}
			svc := NewManagementService(aclRepo, nurseryRepo)
			err := svc.ConfirmNursery(context.Background(), tt.user, 1)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) && (err == nil || err.Error() != tt.wantErr.Error()) {
					t.Fatalf("expected %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
		})
	}
}

func TestManagementService_StopInvest(t *testing.T) {
	tests := []struct {
		name    string
		nursery *repo.Nursery
		user    *repo.User
		hasACL  bool
		wantErr error
	}{
		{name: "not confirmed", nursery: &repo.Nursery{ID: 1, UserID: 1, IsConfirmed: false, StartInvest: true}, user: &repo.User{ID: 1}, wantErr: ErrNurseryNotConfirmed},
		{name: "already stopped", nursery: &repo.Nursery{ID: 1, UserID: 1, IsConfirmed: true, StartInvest: false}, user: &repo.User{ID: 1}, wantErr: ErrInvestAlreadyStopped},
		{name: "owner success", nursery: &repo.Nursery{ID: 1, UserID: 1, IsConfirmed: true, StartInvest: true}, user: &repo.User{ID: 1}},
		{name: "non owner non admin", nursery: &repo.Nursery{ID: 1, UserID: 1, IsConfirmed: true, StartInvest: true}, user: &repo.User{ID: 2}, wantErr: ErrForbidden},
		{name: "admin without acl", nursery: &repo.Nursery{ID: 1, UserID: 1, IsConfirmed: true, StartInvest: true}, user: &repo.User{ID: 2, IsAdmin: true}, wantErr: ErrForbidden},
		{name: "admin with acl success", nursery: &repo.Nursery{ID: 1, UserID: 1, IsConfirmed: true, StartInvest: true}, user: &repo.User{ID: 2, IsAdmin: true}, hasACL: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nurseryRepo := &fakeNurseryRepo{
				getByIDFn: func(_ context.Context, _ int64) (*repo.Nursery, error) { return tt.nursery, nil },
			}
			aclRepo := &fakeACLRepo{
				userHasPermissionFn: func(_ context.Context, _ int64, _ string) (bool, error) { return tt.hasACL, nil },
			}
			svc := NewManagementService(aclRepo, nurseryRepo)
			err := svc.StopInvest(context.Background(), tt.user, 1)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
		})
	}
}

func TestManagementService_CreateNurseryPercentAndListInsestitions(t *testing.T) {
	tests := []struct {
		name    string
		nursery *repo.Nursery
		user    *repo.User
		hasACL  bool
		wantErr error
	}{
		{name: "nursery not confirmed", nursery: &repo.Nursery{ID: 1, UserID: 1, IsConfirmed: false}, user: &repo.User{ID: 1}, wantErr: ErrNurseryNotConfirmed},
		{name: "owner success", nursery: &repo.Nursery{ID: 1, UserID: 1, IsConfirmed: true}, user: &repo.User{ID: 1}},
		{name: "non owner non admin", nursery: &repo.Nursery{ID: 1, UserID: 1, IsConfirmed: true}, user: &repo.User{ID: 3}, wantErr: ErrForbidden},
		{name: "admin without acl", nursery: &repo.Nursery{ID: 1, UserID: 1, IsConfirmed: true}, user: &repo.User{ID: 3, IsAdmin: true}, wantErr: ErrForbidden},
		{name: "admin with acl success", nursery: &repo.Nursery{ID: 1, UserID: 1, IsConfirmed: true}, user: &repo.User{ID: 3, IsAdmin: true}, hasACL: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nurseryRepo := &fakeNurseryRepo{
				getByIDFn: func(_ context.Context, _ int64) (*repo.Nursery, error) { return tt.nursery, nil },
				createPercentFn: func(_ context.Context, p *repo.NurseryPercent) error {
					p.ID = 5
					return nil
				},
				listInsestitionsByUser: func(_ context.Context, userID int64, filter repo.InsestitionFilter) ([]repo.NurseryInsestition, error) {
					return []repo.NurseryInsestition{{ID: 1, UserID: userID}}, nil
				},
			}
			aclRepo := &fakeACLRepo{
				userHasPermissionFn: func(_ context.Context, _ int64, _ string) (bool, error) { return tt.hasACL, nil },
			}
			svc := NewManagementService(aclRepo, nurseryRepo)

			item, err := svc.CreateNurseryPercent(context.Background(), tt.user, 1, 10, 3)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if item.ID != 5 {
				t.Fatalf("unexpected item: %+v", item)
			}

			got, err := svc.GetMyInsestitions(context.Background(), tt.user.ID, repo.InsestitionFilter{SortBy: "money_start_desc"})
			if err != nil {
				t.Fatalf("get my insestitions error: %v", err)
			}
			if len(got) != 1 || got[0].UserID != tt.user.ID {
				t.Fatalf("unexpected list: %+v", got)
			}
		})
	}
}

func TestManagementService_StartInvestmentErrors(t *testing.T) {
	start := time.Date(2026, 4, 24, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name    string
		nursery *repo.Nursery
		percent *repo.NurseryPercent
		wantErr error
	}{
		{name: "nursery not confirmed", nursery: &repo.Nursery{ID: 1, IsConfirmed: false, StartInvest: true}, wantErr: ErrNurseryNotConfirmed},
		{name: "invest disabled", nursery: &repo.Nursery{ID: 1, IsConfirmed: true, StartInvest: false}, wantErr: ErrNurseryInvestNotEnabled},
		{name: "invalid months", nursery: &repo.Nursery{ID: 1, IsConfirmed: true, StartInvest: true}, percent: &repo.NurseryPercent{ID: 1, NurseryID: 1, Percent: 10, Months: 0}, wantErr: ErrInvalidInvestmentPeriod},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nurseryRepo := &fakeNurseryRepo{
				getByIDFn: func(_ context.Context, _ int64) (*repo.Nursery, error) { return tt.nursery, nil },
				getPercentByIDFn: func(_ context.Context, _ int64, _ int64) (*repo.NurseryPercent, error) {
					if tt.percent == nil {
						return nil, repo.ErrNurseryPercentNotFound
					}
					return tt.percent, nil
				},
			}
			svc := NewManagementService(&fakeACLRepo{}, nurseryRepo)
			_, err := svc.StartInvestment(context.Background(), &repo.User{ID: 1}, 1, 1, 100, start)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}
}
