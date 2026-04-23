package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"my-diplom/internal/repo"
)

const PermissionConfirmNursery = "Подтверждение питомника"
const PermissionStartInvest = "Может начать инвестирование"
const PermissionCreatePercent = "Создать процент"
const PermissionConfirmInsestition = "Подтвердить инвестирование"

var ErrForbidden = errors.New("forbidden")
var ErrNurseryNotConfirmed = errors.New("nursery is not confirmed")
var ErrInvestAlreadyStarted = errors.New("invest already started")
var ErrInvestAlreadyStopped = errors.New("invest already stopped")
var ErrNurseryInvestNotEnabled = errors.New("nursery invest is not enabled")
var ErrInvalidInvestmentPeriod = errors.New("invalid investment period")
var ErrInsestitionAlreadyConfirmed = errors.New("insestition already confirmed")

type ManagementService struct {
	aclRepo     repo.ACLRepository
	nurseryRepo repo.NurseryRepository
}

func NewManagementService(aclRepo repo.ACLRepository, nurseryRepo repo.NurseryRepository) *ManagementService {
	return &ManagementService{aclRepo: aclRepo, nurseryRepo: nurseryRepo}
}

func (s *ManagementService) ListACLNames(ctx context.Context) ([]repo.ACLName, error) {
	return s.aclRepo.List(ctx)
}

func (s *ManagementService) CreateACLName(ctx context.Context, name string) (*repo.ACLName, error) {
	return s.aclRepo.Create(ctx, strings.TrimSpace(name))
}

func (s *ManagementService) DeleteACLName(ctx context.Context, id int64) error {
	return s.aclRepo.SoftDelete(ctx, id)
}

func (s *ManagementService) CreateNursery(ctx context.Context, userID int64, name, description string) (*repo.Nursery, error) {
	nursery := &repo.Nursery{
		Name:        strings.TrimSpace(name),
		Description: strings.TrimSpace(description),
		UserID:      userID,
	}

	if err := s.nurseryRepo.Create(ctx, nursery); err != nil {
		return nil, err
	}
	return nursery, nil
}

func (s *ManagementService) ConfirmNursery(ctx context.Context, user *repo.User, nurseryID int64) error {
	if !user.IsAdmin {
		return ErrForbidden
	}

	hasPermission, err := s.aclRepo.UserHasPermission(ctx, user.ID, PermissionConfirmNursery)
	if err != nil {
		return err
	}
	if !hasPermission {
		return ErrForbidden
	}

	return s.nurseryRepo.Confirm(ctx, nurseryID, time.Now())
}

func (s *ManagementService) StartInvest(ctx context.Context, user *repo.User, nurseryID int64) error {
	nursery, err := s.nurseryRepo.GetByID(ctx, nurseryID)
	if err != nil {
		return err
	}
	if !nursery.IsConfirmed {
		return ErrNurseryNotConfirmed
	}
	if nursery.StartInvest {
		return ErrInvestAlreadyStarted
	}

	// Owner can start invest without extra ACL.
	if nursery.UserID == user.ID {
		return s.nurseryRepo.StartInvest(ctx, nurseryID, time.Now())
	}

	// Otherwise admin with explicit ACL is required.
	if !user.IsAdmin {
		return ErrForbidden
	}

	hasPermission, err := s.aclRepo.UserHasPermission(ctx, user.ID, PermissionStartInvest)
	if err != nil {
		return err
	}
	if !hasPermission {
		return ErrForbidden
	}

	return s.nurseryRepo.StartInvest(ctx, nurseryID, time.Now())
}

func (s *ManagementService) StopInvest(ctx context.Context, user *repo.User, nurseryID int64) error {
	nursery, err := s.nurseryRepo.GetByID(ctx, nurseryID)
	if err != nil {
		return err
	}
	if !nursery.IsConfirmed {
		return ErrNurseryNotConfirmed
	}
	if !nursery.StartInvest {
		return ErrInvestAlreadyStopped
	}

	// Owner can stop invest without extra ACL.
	if nursery.UserID == user.ID {
		return s.nurseryRepo.StopInvest(ctx, nurseryID, time.Now())
	}

	// Otherwise admin with explicit ACL is required.
	if !user.IsAdmin {
		return ErrForbidden
	}

	hasPermission, err := s.aclRepo.UserHasPermission(ctx, user.ID, PermissionStartInvest)
	if err != nil {
		return err
	}
	if !hasPermission {
		return ErrForbidden
	}

	return s.nurseryRepo.StopInvest(ctx, nurseryID, time.Now())
}

func (s *ManagementService) CreateNurseryPercent(ctx context.Context, user *repo.User, nurseryID int64, percentValue int, months int) (*repo.NurseryPercent, error) {
	nursery, err := s.nurseryRepo.GetByID(ctx, nurseryID)
	if err != nil {
		return nil, err
	}
	if !nursery.IsConfirmed {
		return nil, ErrNurseryNotConfirmed
	}

	// Owner can create percent without extra ACL.
	if nursery.UserID != user.ID {
		if !user.IsAdmin {
			return nil, ErrForbidden
		}
		hasPermission, err := s.aclRepo.UserHasPermission(ctx, user.ID, PermissionCreatePercent)
		if err != nil {
			return nil, err
		}
		if !hasPermission {
			return nil, ErrForbidden
		}
	}

	item := &repo.NurseryPercent{
		NurseryID: nurseryID,
		Percent:   percentValue,
		Months:    months,
	}
	if err := s.nurseryRepo.CreatePercent(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *ManagementService) StartInvestment(ctx context.Context, user *repo.User, nurseryID int64, percentID int64, moneyStart uint64, startInvestition time.Time) (*repo.NurseryInsestition, error) {
	nursery, err := s.nurseryRepo.GetByID(ctx, nurseryID)
	if err != nil {
		return nil, err
	}
	if !nursery.IsConfirmed {
		return nil, ErrNurseryNotConfirmed
	}
	if !nursery.StartInvest {
		return nil, ErrNurseryInvestNotEnabled
	}

	percent, err := s.nurseryRepo.GetPercentByID(ctx, nurseryID, percentID)
	if err != nil {
		return nil, err
	}
	if percent.Months <= 0 {
		return nil, ErrInvalidInvestmentPeriod
	}

	endInvestition := startInvestition.AddDate(0, percent.Months, 0)
	// Business expectation: end date must be after start date.
	if !endInvestition.After(startInvestition) {
		return nil, ErrInvalidInvestmentPeriod
	}

	moneyEnd := moneyStart + (moneyStart*uint64(percent.Percent))/100

	item := &repo.NurseryInsestition{
		NurseryID:        nurseryID,
		UserID:           user.ID,
		PercentID:        percentID,
		MoneyStart:       moneyStart,
		MoneyEnd:         moneyEnd,
		StartInvestition: startInvestition,
		EndInvestition:   endInvestition,
		IsConfirmed:      false,
	}
	if err := s.nurseryRepo.CreateInsestition(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *ManagementService) ConfirmInsestition(ctx context.Context, user *repo.User, nurseryID int64, insestitionID int64) error {
	nursery, err := s.nurseryRepo.GetByID(ctx, nurseryID)
	if err != nil {
		return err
	}
	if !nursery.IsConfirmed {
		return ErrNurseryNotConfirmed
	}

	item, err := s.nurseryRepo.GetInsestitionByID(ctx, nurseryID, insestitionID)
	if err != nil {
		return err
	}
	if item.IsConfirmed {
		return ErrInsestitionAlreadyConfirmed
	}

	// Nursery owner can confirm.
	if nursery.UserID == user.ID {
		return s.nurseryRepo.ConfirmInsestition(ctx, nurseryID, insestitionID)
	}

	// Or user with ACL.
	hasPermission, err := s.aclRepo.UserHasPermission(ctx, user.ID, PermissionConfirmInsestition)
	if err != nil {
		return err
	}
	if !hasPermission {
		return ErrForbidden
	}

	return s.nurseryRepo.ConfirmInsestition(ctx, nurseryID, insestitionID)
}

func (s *ManagementService) GetMyInsestitions(ctx context.Context, userID int64, filter repo.InsestitionFilter) ([]repo.NurseryInsestition, error) {
	return s.nurseryRepo.ListInsestitionsByUser(ctx, userID, filter)
}

func (s *ManagementService) EarlyFinishInsestition(ctx context.Context, user *repo.User, nurseryID int64, insestitionID int64) error {
	nursery, err := s.nurseryRepo.GetByID(ctx, nurseryID)
	if err != nil {
		return err
	}
	if !nursery.IsConfirmed {
		return ErrNurseryNotConfirmed
	}

	item, err := s.nurseryRepo.GetInsestitionByID(ctx, nurseryID, insestitionID)
	if err != nil {
		return err
	}

	if item.UserID != user.ID {
		return ErrForbidden
	}

	return s.nurseryRepo.EarlyFinishInsestition(ctx, nurseryID, insestitionID, time.Now())
}
