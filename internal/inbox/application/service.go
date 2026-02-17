package application

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/hendra/honda-api-v1/internal/inbox/domain"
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

var tabStatusMap = map[string]map[string]struct{}{
	"request": {
		"draft": {},
	},
	"pending": {
		"approved": {},
	},
	"progress": {
		"active": {},
		"late":   {},
		"repo":   {},
	},
	"completed": {
		"paid_off": {},
	},
	"cancelled": {
		"cancelled": {},
	},
}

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

var knownRoles = map[string]struct{}{
	roleSuperAdmin:  {},
	roleAdminCabang: {},
	roleSales:       {},
	roleSurveyor:    {},
	roleCollection:  {},
	roleFinance:     {},
	roleCustomer:    {},
	"SYSTEM":        {},
}

// Service orchestrates inbox use cases.
type Service struct {
	repo domain.Repository
}

// NewService creates inbox use case service.
func NewService(repo domain.Repository) *Service {
	return &Service{repo: repo}
}

// ListContracts returns inbox contracts by tab and role.
func (s *Service) ListContracts(ctx context.Context, actor Actor, tab string, role *string, page, limit int) ([]domain.InboxItem, int, error) {
	tab = strings.ToLower(strings.TrimSpace(tab))
	if _, ok := tabStatusMap[tab]; !ok {
		return nil, 0, fmt.Errorf("tab invalid: %w", domain.ErrValidation)
	}
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	effectiveRole, err := s.resolveRole(actor, role)
	if err != nil {
		return nil, 0, err
	}
	contracts, err := s.repo.ListInboxContracts(ctx)
	if err != nil {
		return nil, 0, err
	}

	items := make([]domain.InboxItem, 0)
	for _, contract := range contracts {
		if _, ok := tabStatusMap[tab][strings.ToLower(contract.Status)]; !ok {
			continue
		}

		if !s.canAccessContract(actor, contract) {
			continue
		}
		tasks, err := s.repo.ListInboxTasksByContractID(ctx, contract.ContractID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				continue
			}
			return nil, 0, err
		}
		currentTask := selectCurrentTask(tasks)
		if !s.matchRoleForInbox(effectiveRole, currentTask) {
			continue
		}

		customer, err := s.repo.FindInboxCustomerByID(ctx, contract.CustomerID)
		if err != nil {
			return nil, 0, err
		}
		motor, err := s.repo.FindInboxMotorByID(ctx, contract.MotorID)
		if err != nil {
			return nil, 0, err
		}

		var currentTaskName *string
		if currentTask != nil {
			name := currentTask.TaskName
			currentTaskName = &name
		}
		motorName := fmt.Sprintf("%s %s %d", motor.Merk, motor.MotorType, motor.Tahun)
		items = append(items, domain.InboxItem{
			ContractID:      contract.ContractID,
			ContractNumber:  cloneStringPtr(contract.ContractNumber),
			CustomerName:    customer.NamaLengkap,
			MotorName:       strings.TrimSpace(motorName),
			RequestDate:     contract.RequestDate,
			Status:          contract.Status,
			CurrentTaskName: currentTaskName,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].RequestDate.Equal(items[j].RequestDate) {
			return items[i].ContractID > items[j].ContractID
		}
		return items[i].RequestDate.After(items[j].RequestDate)
	})

	total := len(items)
	start := (page - 1) * limit
	if start >= total {
		return []domain.InboxItem{}, total, nil
	}
	end := start + limit
	if end > total {
		end = total
	}
	return items[start:end], total, nil
}

// GetProgress returns progress detail by contract.
func (s *Service) GetProgress(ctx context.Context, actor Actor, contractID int64) (domain.ContractProgress, error) {
	if contractID <= 0 {
		return domain.ContractProgress{}, fmt.Errorf("contract id invalid: %w", domain.ErrValidation)
	}
	contract, err := s.repo.FindInboxContractByID(ctx, contractID)
	if err != nil {
		return domain.ContractProgress{}, err
	}
	if !s.canAccessContract(actor, contract) {
		return domain.ContractProgress{}, domain.ErrForbidden
	}

	customer, err := s.repo.FindInboxCustomerByID(ctx, contract.CustomerID)
	if err != nil {
		return domain.ContractProgress{}, err
	}
	motor, err := s.repo.FindInboxMotorByID(ctx, contract.MotorID)
	if err != nil {
		return domain.ContractProgress{}, err
	}
	product, err := s.repo.FindInboxProductByID(ctx, contract.ProductID)
	if err != nil {
		return domain.ContractProgress{}, err
	}
	tasks, err := s.repo.ListInboxTasksByContractID(ctx, contract.ContractID)
	if err != nil {
		return domain.ContractProgress{}, err
	}
	sort.Slice(tasks, func(i, j int) bool {
		if tasks[i].SequenceNo == tasks[j].SequenceNo {
			return tasks[i].TaskID < tasks[j].TaskID
		}
		return tasks[i].SequenceNo < tasks[j].SequenceNo
	})

	return domain.ContractProgress{
		Contract: contract,
		Customer: customer,
		Motor:    motor,
		Product:  product,
		Tasks:    tasks,
	}, nil
}

func (s *Service) resolveRole(actor Actor, requested *string) (string, error) {
	if requested != nil && strings.TrimSpace(*requested) != "" {
		role := strings.ToUpper(strings.TrimSpace(*requested))
		if _, ok := knownRoles[role]; !ok {
			return "", fmt.Errorf("role invalid: %w", domain.ErrValidation)
		}
		if hasRole(actor, roleSuperAdmin) || hasRole(actor, roleAdminCabang) {
			return role, nil
		}
		if hasRole(actor, role) {
			return role, nil
		}
		return "", domain.ErrForbidden
	}
	if len(actor.Roles) == 0 {
		return "", nil
	}
	role := strings.ToUpper(strings.TrimSpace(actor.Roles[0]))
	if _, ok := knownRoles[role]; !ok {
		return "", nil
	}
	return role, nil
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

func (s *Service) matchRoleForInbox(role string, currentTask *domain.Task) bool {
	if role == "" {
		return true
	}
	if role == roleSuperAdmin || role == roleAdminCabang {
		return true
	}
	if currentTask == nil {
		return false
	}
	taskRole := strings.ToUpper(strings.TrimSpace(roleNameByID[currentTask.RoleID]))
	return taskRole == role
}

func selectCurrentTask(tasks []domain.Task) *domain.Task {
	if len(tasks) == 0 {
		return nil
	}
	sort.Slice(tasks, func(i, j int) bool {
		if tasks[i].SequenceNo == tasks[j].SequenceNo {
			return tasks[i].TaskID < tasks[j].TaskID
		}
		return tasks[i].SequenceNo < tasks[j].SequenceNo
	})
	for i := range tasks {
		status := strings.ToLower(strings.TrimSpace(tasks[i].Status))
		if status == "inprogress" {
			task := tasks[i]
			return &task
		}
	}
	last := tasks[len(tasks)-1]
	return &last
}

func cloneStringPtr(value *string) *string {
	if value == nil {
		return nil
	}
	v := *value
	return &v
}

func hasRole(actor Actor, role string) bool {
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

// MapErrorToHTTP maps inbox errors into HTTP status and machine code.
func MapErrorToHTTP(err error) (int, string) {
	switch {
	case err == nil:
		return 200, ""
	case errors.Is(err, domain.ErrNotFound):
		return 404, "NOT_FOUND"
	case errors.Is(err, domain.ErrValidation):
		return 422, "VALIDATION_ERROR"
	case errors.Is(err, domain.ErrForbidden):
		return 403, "FORBIDDEN"
	default:
		return 500, "INTERNAL_ERROR"
	}
}
