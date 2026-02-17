package application

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/hendra/honda-api-v1/internal/dashboard/domain"
)

const (
	roleSuperAdmin  = "SUPER_ADMIN"
	roleAdminCabang = "ADMIN_CABANG"
	roleSales       = "SALES"
	roleSurveyor    = "SURVEYOR"
	roleCollection  = "COLLECTION"
	roleFinance     = "FINANCE"
	roleCustomer    = "CUSTOMER"
)

var roleNameByID = map[int64]string{
	1: roleSuperAdmin,
	2: roleAdminCabang,
	3: roleSales,
	4: roleSurveyor,
	5: roleCollection,
	6: roleFinance,
	7: roleCustomer,
	8: "SYSTEM",
}

// Service orchestrates dashboard summary use case.
type Service struct {
	repo domain.Repository
}

// NewService creates dashboard use case service.
func NewService(repo domain.Repository) *Service {
	return &Service{repo: repo}
}

// Summary returns dashboard metrics for current actor role scope.
func (s *Service) Summary(ctx context.Context, actor Actor) (domain.Summary, error) {
	contracts, err := s.repo.ListDashboardContracts(ctx)
	if err != nil {
		return domain.Summary{}, err
	}
	allowedContracts := make(map[int64]struct{}, len(contracts))

	out := domain.Summary{}
	for _, contract := range contracts {
		if !s.canAccessContract(actor, contract) {
			continue
		}
		allowedContracts[contract.ContractID] = struct{}{}
		out.TotalContracts++
		if strings.EqualFold(strings.TrimSpace(contract.Status), "active") {
			out.ActiveContracts++
		}
	}

	tasks, err := s.repo.ListDashboardTasks(ctx)
	if err != nil {
		return domain.Summary{}, err
	}
	currentTaskByContract := make(map[int64]domain.Task)
	for _, task := range tasks {
		if _, ok := allowedContracts[task.ContractID]; !ok {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(task.Status), "inprogress") {
			continue
		}
		current, ok := currentTaskByContract[task.ContractID]
		if !ok || task.SequenceNo < current.SequenceNo || (task.SequenceNo == current.SequenceNo && task.TaskID < current.TaskID) {
			currentTaskByContract[task.ContractID] = task
		}
	}
	for _, task := range currentTaskByContract {
		if s.canCountTaskForActor(actor, task.RoleID) {
			out.PendingTasks++
		}
	}

	today := dateOnly(time.Now().UTC())
	overdueContracts := make(map[int64]struct{})

	schedules, err := s.repo.ListDashboardSchedules(ctx)
	if err != nil {
		return domain.Summary{}, err
	}
	for _, schedule := range schedules {
		if _, ok := allowedContracts[schedule.ContractID]; !ok {
			continue
		}
		status := strings.ToLower(strings.TrimSpace(schedule.StatusPembayaran))
		dueDate := dateOnly(schedule.JatuhTempo)

		if dueDate.Equal(today) && status != "paid" {
			out.DueToday++
		}
		if status == "overdue" || (dueDate.Before(today) && status != "paid") {
			overdueContracts[schedule.ContractID] = struct{}{}
		}
	}
	out.OverdueContracts = len(overdueContracts)

	payments, err := s.repo.ListDashboardPayments(ctx)
	if err != nil {
		return domain.Summary{}, err
	}
	for _, payment := range payments {
		if _, ok := allowedContracts[payment.ContractID]; !ok {
			continue
		}
		if dateOnly(payment.TanggalBayar).Equal(today) {
			out.TotalCollectionToday = round2(out.TotalCollectionToday + payment.JumlahBayar)
		}
	}

	return out, nil
}

func (s *Service) canAccessContract(actor Actor, contract domain.Contract) bool {
	if hasRole(actor, roleSuperAdmin) || hasRole(actor, roleAdminCabang) {
		return true
	}
	if hasRole(actor, roleCustomer) && !hasAnyRole(actor, roleSales, roleSurveyor, roleCollection, roleFinance) {
		return contract.CreatedByUserID == actor.UserID
	}
	return true
}

func (s *Service) canCountTaskForActor(actor Actor, taskRoleID int64) bool {
	if hasRole(actor, roleSuperAdmin) || hasRole(actor, roleAdminCabang) {
		return true
	}
	if hasRole(actor, roleCustomer) && !hasAnyRole(actor, roleSales, roleSurveyor, roleCollection, roleFinance) {
		return false
	}
	taskRole, ok := roleNameByID[taskRoleID]
	if !ok {
		return false
	}
	return hasRole(actor, taskRole)
}

func hasRole(actor Actor, role string) bool {
	if role == "" {
		return false
	}
	for _, item := range actor.Roles {
		if strings.EqualFold(strings.TrimSpace(item), strings.TrimSpace(role)) {
			return true
		}
	}
	return false
}

func hasAnyRole(actor Actor, roles ...string) bool {
	for _, role := range roles {
		if hasRole(actor, role) {
			return true
		}
	}
	return false
}

func dateOnly(value time.Time) time.Time {
	t := value.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}

// MapErrorToHTTP maps dashboard errors into HTTP status and machine code.
func MapErrorToHTTP(err error) (int, string) {
	switch {
	case err == nil:
		return 200, ""
	case errors.Is(err, domain.ErrNotFound):
		return 404, "NOT_FOUND"
	case errors.Is(err, domain.ErrConflict):
		return 409, "CONFLICT"
	case errors.Is(err, domain.ErrValidation):
		return 422, "VALIDATION_ERROR"
	case errors.Is(err, domain.ErrForbidden):
		return 403, "FORBIDDEN"
	default:
		return 500, "INTERNAL_ERROR"
	}
}
