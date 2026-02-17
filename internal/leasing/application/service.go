package application

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/hendra/honda-api-v1/internal/leasing/domain"
)

const (
	roleSuperAdmin  = "SUPER_ADMIN"
	roleAdminCabang = "ADMIN_CABANG"
	roleSales       = "SALES"
	roleSurveyor    = "SURVEYOR"
	roleCollection  = "COLLECTION"
	roleFinance     = "FINANCE"
	roleCustomer    = "CUSTOMER"
	roleSystem      = "SYSTEM"
)

var allowedContractTargets = map[string]struct{}{
	domain.ContractStatusApproved:  {},
	domain.ContractStatusActive:    {},
	domain.ContractStatusCancelled: {},
}

var allowedFileType = map[string]struct{}{
	"png":  {},
	"jpg":  {},
	"jpeg": {},
	"pdf":  {},
	"doc":  {},
	"docx": {},
}

var allowedTaskStatus = map[string]struct{}{
	domain.TaskStatusInProgress: {},
	domain.TaskStatusCompleted:  {},
	domain.TaskStatusCancelled:  {},
}

var allowedTaskAttributeStatus = map[string]struct{}{
	domain.TaskAttributeStatusInProgress: {},
	domain.TaskAttributeStatusPending:    {},
	domain.TaskAttributeStatusCompleted:  {},
	domain.TaskAttributeStatusCancelled:  {},
}

var roleNameByID = map[int64]string{
	1: roleSuperAdmin,
	2: roleAdminCabang,
	3: roleSales,
	4: roleSurveyor,
	5: roleCollection,
	6: roleFinance,
	7: roleCustomer,
	8: roleSystem,
}

// Service orchestrates phase 4-5 leasing use cases.
type Service struct {
	repo domain.Repository
}

// NewService creates leasing use case service.
func NewService(repo domain.Repository) *Service {
	return &Service{repo: repo}
}

// ListProducts returns paginated leasing products.
func (s *Service) ListProducts(ctx context.Context, page, limit int) ([]domain.LeasingProduct, int, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return s.repo.ListProducts(ctx, page, limit)
}

// Simulate computes simulation result using motor and product setup.
func (s *Service) Simulate(ctx context.Context, input SimulationInput) (domain.SimulationResult, error) {
	if input.MotorID <= 0 || input.ProductID <= 0 || input.DPDibayar <= 0 {
		return domain.SimulationResult{}, fmt.Errorf("missing required field: %w", domain.ErrValidation)
	}

	motor, err := s.repo.FindMotorBasisByID(ctx, input.MotorID)
	if err != nil {
		return domain.SimulationResult{}, err
	}
	if motor.HargaOTR <= 0 {
		return domain.SimulationResult{}, fmt.Errorf("invalid motor price: %w", domain.ErrValidation)
	}

	product, err := s.repo.FindProductByID(ctx, input.ProductID)
	if err != nil {
		return domain.SimulationResult{}, err
	}

	tenor := product.TenorBulan
	if input.TenorOverride != nil {
		if *input.TenorOverride < 12 || *input.TenorOverride > 60 {
			return domain.SimulationResult{}, fmt.Errorf("tenor_override out of range: %w", domain.ErrValidation)
		}
		tenor = *input.TenorOverride
	}

	result, err := calculateFinancials(product, motor.HargaOTR, input.DPDibayar, tenor)
	if err != nil {
		return domain.SimulationResult{}, err
	}
	return result, nil
}

// CreateContract creates draft contract and bootstraps tasks from template.
func (s *Service) CreateContract(ctx context.Context, actor Actor, idempotencyKey string, input CreateContractInput) (domain.Contract, error) {
	if strings.TrimSpace(idempotencyKey) == "" || len(strings.TrimSpace(idempotencyKey)) < 8 {
		return domain.Contract{}, fmt.Errorf("invalid idempotency key: %w", domain.ErrValidation)
	}
	if input.CustomerID <= 0 || input.MotorID <= 0 || input.ProductID <= 0 || input.TenorBulan < 12 || input.TenorBulan > 60 || input.DPDibayar <= 0 {
		return domain.Contract{}, fmt.Errorf("missing required field: %w", domain.ErrValidation)
	}

	existing, err := s.repo.FindContractByIdempotencyKey(ctx, strings.TrimSpace(idempotencyKey))
	if err == nil {
		return existing, nil
	}
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return domain.Contract{}, err
	}

	if _, err := s.repo.FindCustomerInfoByID(ctx, input.CustomerID); err != nil {
		return domain.Contract{}, err
	}
	motor, err := s.repo.FindMotorBasisByID(ctx, input.MotorID)
	if err != nil {
		return domain.Contract{}, err
	}
	if motor.StatusUnit != "ready" && motor.StatusUnit != "booked" {
		return domain.Contract{}, fmt.Errorf("motor must be ready/booked: %w", domain.ErrValidation)
	}
	product, err := s.repo.FindProductByID(ctx, input.ProductID)
	if err != nil {
		return domain.Contract{}, err
	}

	result, err := calculateFinancials(product, motor.HargaOTR, input.DPDibayar, input.TenorBulan)
	if err != nil {
		return domain.Contract{}, err
	}

	requestDate := currentDateUTC()
	if input.RequestDate != nil {
		requestDate = dateOnly(*input.RequestDate)
	}
	now := time.Now().UTC().Truncate(time.Second)
	contract := domain.Contract{
		RequestDate:     requestDate,
		TenorBulan:      result.TenorBulan,
		NilaiKendaraan:  result.NilaiKendaraan,
		DPDibayar:       result.DPDibayar,
		PokokPinjaman:   result.PokokPinjaman,
		TotalPinjaman:   result.TotalPinjaman,
		CicilanPerBulan: result.CicilanPerBulan,
		Status:          domain.ContractStatusDraft,
		CreatedAt:       now,
		UpdatedAt:       now,
		CustomerID:      input.CustomerID,
		MotorID:         input.MotorID,
		ProductID:       input.ProductID,
		CreatedByUserID: actor.UserID,
	}

	created, err := s.repo.CreateContract(ctx, contract)
	if err != nil {
		return domain.Contract{}, err
	}
	if motor.StatusUnit == "ready" {
		if err := s.repo.SetMotorStatus(ctx, created.MotorID, "booked"); err != nil {
			return domain.Contract{}, err
		}
	}

	if err := s.bootstrapContractTasks(ctx, created.ContractID); err != nil {
		return domain.Contract{}, err
	}
	if err := s.repo.SaveContractIdempotencyKey(ctx, strings.TrimSpace(idempotencyKey), created.ContractID); err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return s.repo.FindContractByIdempotencyKey(ctx, strings.TrimSpace(idempotencyKey))
		}
		return domain.Contract{}, err
	}

	return created, nil
}

// GetContractDetail returns contract aggregate details.
func (s *Service) GetContractDetail(ctx context.Context, actor Actor, contractID int64) (domain.ContractDetail, error) {
	if contractID <= 0 {
		return domain.ContractDetail{}, fmt.Errorf("contract id invalid: %w", domain.ErrValidation)
	}
	contract, err := s.repo.FindContractByID(ctx, contractID)
	if err != nil {
		return domain.ContractDetail{}, err
	}
	if hasRole(actor, roleCustomer) && !hasAnyRole(actor, roleAdminCabang, roleSuperAdmin, roleSales, roleSurveyor, roleCollection, roleFinance) {
		if contract.CreatedByUserID != actor.UserID {
			return domain.ContractDetail{}, domain.ErrForbidden
		}
	}

	customer, err := s.repo.FindCustomerInfoByID(ctx, contract.CustomerID)
	if err != nil {
		return domain.ContractDetail{}, err
	}
	motor, err := s.repo.FindMotorInfoByID(ctx, contract.MotorID)
	if err != nil {
		return domain.ContractDetail{}, err
	}
	product, err := s.repo.FindProductByID(ctx, contract.ProductID)
	if err != nil {
		return domain.ContractDetail{}, err
	}
	documents, err := s.repo.ListContractDocuments(ctx, contract.ContractID)
	if err != nil {
		return domain.ContractDetail{}, err
	}

	return domain.ContractDetail{
		Contract:  contract,
		Customer:  customer,
		Motor:     motor,
		Product:   product,
		Documents: documents,
	}, nil
}

// UpdateContractApplication edits draft application and recalculates financial values.
func (s *Service) UpdateContractApplication(ctx context.Context, actor Actor, contractID int64, input UpdateContractApplicationInput) (domain.Contract, error) {
	if contractID <= 0 {
		return domain.Contract{}, fmt.Errorf("contract id invalid: %w", domain.ErrValidation)
	}
	if !hasAnyRole(actor, roleCustomer, roleSales, roleAdminCabang, roleSuperAdmin) {
		return domain.Contract{}, domain.ErrForbidden
	}

	contract, err := s.repo.FindContractByID(ctx, contractID)
	if err != nil {
		return domain.Contract{}, err
	}
	if contract.Status != domain.ContractStatusDraft {
		return domain.Contract{}, fmt.Errorf("contract is not draft: %w", domain.ErrValidation)
	}

	nextMotorID := contract.MotorID
	if input.MotorID != nil {
		if *input.MotorID <= 0 {
			return domain.Contract{}, fmt.Errorf("motor_id invalid: %w", domain.ErrValidation)
		}
		nextMotorID = *input.MotorID
	}
	nextProductID := contract.ProductID
	if input.ProductID != nil {
		if *input.ProductID <= 0 {
			return domain.Contract{}, fmt.Errorf("product_id invalid: %w", domain.ErrValidation)
		}
		nextProductID = *input.ProductID
	}
	nextTenor := contract.TenorBulan
	if input.TenorBulan != nil {
		if *input.TenorBulan < 12 || *input.TenorBulan > 60 {
			return domain.Contract{}, fmt.Errorf("tenor_bulan invalid: %w", domain.ErrValidation)
		}
		nextTenor = *input.TenorBulan
	}
	nextDP := contract.DPDibayar
	if input.DPDibayar != nil {
		if *input.DPDibayar <= 0 {
			return domain.Contract{}, fmt.Errorf("dp_dibayar invalid: %w", domain.ErrValidation)
		}
		nextDP = *input.DPDibayar
	}

	nextMotor, err := s.repo.FindMotorBasisByID(ctx, nextMotorID)
	if err != nil {
		return domain.Contract{}, err
	}
	if nextMotor.StatusUnit != "ready" && nextMotor.StatusUnit != "booked" {
		return domain.Contract{}, fmt.Errorf("motor must be ready/booked: %w", domain.ErrValidation)
	}
	nextProduct, err := s.repo.FindProductByID(ctx, nextProductID)
	if err != nil {
		return domain.Contract{}, err
	}

	result, err := calculateFinancials(nextProduct, nextMotor.HargaOTR, nextDP, nextTenor)
	if err != nil {
		return domain.Contract{}, err
	}

	if nextMotorID != contract.MotorID {
		if err := s.repo.SetMotorStatus(ctx, contract.MotorID, "ready"); err != nil {
			return domain.Contract{}, err
		}
		if nextMotor.StatusUnit == "ready" {
			if err := s.repo.SetMotorStatus(ctx, nextMotorID, "booked"); err != nil {
				return domain.Contract{}, err
			}
		}
	}

	contract.MotorID = nextMotorID
	contract.ProductID = nextProductID
	contract.TenorBulan = result.TenorBulan
	contract.NilaiKendaraan = result.NilaiKendaraan
	contract.DPDibayar = result.DPDibayar
	contract.PokokPinjaman = result.PokokPinjaman
	contract.TotalPinjaman = result.TotalPinjaman
	contract.CicilanPerBulan = result.CicilanPerBulan
	contract.UpdatedAt = time.Now().UTC().Truncate(time.Second)

	return s.repo.UpdateContract(ctx, contract)
}

// RunScoringStub executes MVP scoring stub for pre-approval decision.
func (s *Service) RunScoringStub(ctx context.Context, actor Actor, contractID int64, input ScoringStubInput) (domain.ScoringStubResult, error) {
	if contractID <= 0 {
		return domain.ScoringStubResult{}, fmt.Errorf("contract id invalid: %w", domain.ErrValidation)
	}
	if !hasAnyRole(actor, roleAdminCabang, roleSuperAdmin) {
		return domain.ScoringStubResult{}, domain.ErrForbidden
	}

	contract, err := s.repo.FindContractByID(ctx, contractID)
	if err != nil {
		return domain.ScoringStubResult{}, err
	}
	product, err := s.repo.FindProductByID(ctx, contract.ProductID)
	if err != nil {
		return domain.ScoringStubResult{}, err
	}

	dpPercent := 0.0
	if contract.NilaiKendaraan > 0 {
		dpPercent = (contract.DPDibayar / contract.NilaiKendaraan) * 100
	}
	base := 560.0 + (dpPercent * 9) - (float64(contract.TenorBulan) * 3)
	score := int(math.Round(base))
	if score < 0 {
		score = 0
	}
	if score > 1000 {
		score = 1000
	}

	decision := domain.ScoringDecisionManualReview
	if score >= 650 {
		decision = domain.ScoringDecisionPreApproved
	}
	forced := normalizeOptional(input.ForceDecision)
	if forced != nil {
		if *forced != domain.ScoringDecisionPreApproved && *forced != domain.ScoringDecisionManualReview {
			return domain.ScoringStubResult{}, fmt.Errorf("force_decision invalid: %w", domain.ErrValidation)
		}
		decision = *forced
	}

	reasons := []string{
		"stub scoring executed",
		fmt.Sprintf("dp %.2f%% within %.2f%%-%.2f%%", dpPercent, product.DPPersenMin, product.DPPersenMax),
		fmt.Sprintf("tenor %d bulan", contract.TenorBulan),
	}
	if decision == domain.ScoringDecisionManualReview {
		reasons = append(reasons, "requires manual review")
	}
	if forced != nil {
		reasons = append(reasons, "decision overridden by force_decision")
	}

	return domain.ScoringStubResult{
		ContractID: contract.ContractID,
		Decision:   decision,
		Score:      score,
		Reasons:    reasons,
		Source:     "stub_service",
	}, nil
}

// UpdateContractStatus applies guarded contract status transition.
func (s *Service) UpdateContractStatus(ctx context.Context, actor Actor, contractID int64, input UpdateContractStatusInput) (domain.Contract, error) {
	if contractID <= 0 {
		return domain.Contract{}, fmt.Errorf("contract id invalid: %w", domain.ErrValidation)
	}
	target := strings.ToLower(strings.TrimSpace(input.Status))
	if _, ok := allowedContractTargets[target]; !ok {
		return domain.Contract{}, fmt.Errorf("status transition not allowed in MVP: %w", domain.ErrValidation)
	}

	contract, err := s.repo.FindContractByID(ctx, contractID)
	if err != nil {
		return domain.Contract{}, err
	}
	if contract.Status == target {
		return contract, nil
	}

	switch {
	case contract.Status == domain.ContractStatusDraft && target == domain.ContractStatusApproved:
		if !hasAnyRole(actor, roleAdminCabang, roleSuperAdmin) {
			return domain.Contract{}, domain.ErrForbidden
		}
	case contract.Status == domain.ContractStatusDraft && target == domain.ContractStatusCancelled:
		if !hasAnyRole(actor, roleSales, roleAdminCabang, roleSuperAdmin) {
			return domain.Contract{}, domain.ErrForbidden
		}
	case contract.Status == domain.ContractStatusApproved && target == domain.ContractStatusActive:
		if !hasAnyRole(actor, roleFinance, roleSuperAdmin) {
			return domain.Contract{}, domain.ErrForbidden
		}
	case contract.Status == domain.ContractStatusApproved && target == domain.ContractStatusCancelled:
		if !hasAnyRole(actor, roleAdminCabang, roleSuperAdmin) {
			return domain.Contract{}, domain.ErrForbidden
		}
	default:
		return domain.Contract{}, fmt.Errorf("invalid transition %s -> %s: %w", contract.Status, target, domain.ErrValidation)
	}

	now := time.Now().UTC().Truncate(time.Second)
	contract.Status = target
	contract.UpdatedAt = now
	if target == domain.ContractStatusActive {
		tanggalAkad := dateOnly(now)
		tanggalMulai := dateOnly(now.AddDate(0, 1, 0))
		contract.TanggalAkad = &tanggalAkad
		contract.TanggalMulaiCicil = &tanggalMulai
		if err := s.repo.SetMotorStatus(ctx, contract.MotorID, "leased"); err != nil {
			return domain.Contract{}, err
		}
	}
	if target == domain.ContractStatusCancelled {
		if err := s.repo.SetMotorStatus(ctx, contract.MotorID, "ready"); err != nil {
			return domain.Contract{}, err
		}
		tasks, err := s.repo.ListTasksByContractID(ctx, contract.ContractID)
		if err == nil {
			for _, task := range tasks {
				if task.Status == domain.TaskStatusCompleted || task.Status == domain.TaskStatusCancelled {
					continue
				}
				task.Status = domain.TaskStatusCancelled
				_, _ = s.repo.UpdateTask(ctx, task)
			}
		}
	}

	return s.repo.UpdateContract(ctx, contract)
}

// CreateContractDocument stores contract document metadata.
func (s *Service) CreateContractDocument(ctx context.Context, _ Actor, contractID int64, input CreateContractDocumentInput) (domain.ContractDocument, error) {
	if contractID <= 0 || strings.TrimSpace(input.FileName) == "" || strings.TrimSpace(input.FileURL) == "" || input.FileSize <= 0 {
		return domain.ContractDocument{}, fmt.Errorf("missing required field: %w", domain.ErrValidation)
	}
	fileType := strings.ToLower(strings.TrimSpace(input.FileType))
	if _, ok := allowedFileType[fileType]; !ok {
		return domain.ContractDocument{}, fmt.Errorf("file_type invalid: %w", domain.ErrValidation)
	}
	if _, err := s.repo.FindContractByID(ctx, contractID); err != nil {
		return domain.ContractDocument{}, err
	}

	document := domain.ContractDocument{
		FileName:  strings.TrimSpace(input.FileName),
		FileSize:  input.FileSize,
		FileType:  fileType,
		FileURL:   strings.TrimSpace(input.FileURL),
		CreatedAt: time.Now().UTC().Truncate(time.Second),
	}
	return s.repo.CreateContractDocument(ctx, contractID, document)
}

// ListContractTasks returns task list with attributes sorted by sequence.
func (s *Service) ListContractTasks(ctx context.Context, _ Actor, contractID int64) ([]domain.LeasingTaskWithAttributes, error) {
	if contractID <= 0 {
		return nil, fmt.Errorf("contract id invalid: %w", domain.ErrValidation)
	}
	if _, err := s.repo.FindContractByID(ctx, contractID); err != nil {
		return nil, err
	}

	tasks, err := s.repo.ListTasksByContractID(ctx, contractID)
	if err != nil {
		return nil, err
	}
	sort.Slice(tasks, func(i, j int) bool {
		if tasks[i].SequenceNo == tasks[j].SequenceNo {
			return tasks[i].TaskID < tasks[j].TaskID
		}
		return tasks[i].SequenceNo < tasks[j].SequenceNo
	})

	out := make([]domain.LeasingTaskWithAttributes, 0, len(tasks))
	for _, task := range tasks {
		attrs, err := s.repo.ListTaskAttributesByTaskID(ctx, task.TaskID)
		if err != nil {
			return nil, err
		}
		out = append(out, domain.LeasingTaskWithAttributes{
			LeasingTask: task,
			Attributes:  attrs,
		})
	}
	return out, nil
}

// UpdateTask applies guarded task transition and mutation.
func (s *Service) UpdateTask(ctx context.Context, actor Actor, taskID int64, input UpdateTaskInput) (domain.LeasingTask, error) {
	if taskID <= 0 {
		return domain.LeasingTask{}, fmt.Errorf("task id invalid: %w", domain.ErrValidation)
	}
	task, err := s.repo.FindTaskByID(ctx, taskID)
	if err != nil {
		return domain.LeasingTask{}, err
	}

	ownerRole := roleNameByID[task.RoleID]
	isOwner := ownerRole != "" && hasRole(actor, ownerRole)
	isAdmin := hasAnyRole(actor, roleAdminCabang, roleSuperAdmin)
	if !isOwner && !isAdmin {
		return domain.LeasingTask{}, domain.ErrForbidden
	}

	if input.Status != nil {
		nextStatus := strings.ToLower(strings.TrimSpace(*input.Status))
		if _, ok := allowedTaskStatus[nextStatus]; !ok {
			return domain.LeasingTask{}, fmt.Errorf("task status invalid: %w", domain.ErrValidation)
		}
		if nextStatus != task.Status {
			switch {
			case task.Status == domain.TaskStatusInProgress && nextStatus == domain.TaskStatusCompleted:
				if !isOwner && !hasRole(actor, roleSuperAdmin) {
					return domain.LeasingTask{}, domain.ErrForbidden
				}
			case task.Status == domain.TaskStatusInProgress && nextStatus == domain.TaskStatusCancelled:
				if !isAdmin {
					return domain.LeasingTask{}, domain.ErrForbidden
				}
			default:
				return domain.LeasingTask{}, fmt.Errorf("invalid task transition %s -> %s: %w", task.Status, nextStatus, domain.ErrValidation)
			}
		}
		task.Status = nextStatus
	}

	if input.ActualStartDate != nil {
		start := dateOnly(*input.ActualStartDate)
		task.ActualStartDate = &start
	}
	if input.ActualEndDate != nil {
		end := dateOnly(*input.ActualEndDate)
		if task.ActualStartDate != nil && end.Before(*task.ActualStartDate) {
			return domain.LeasingTask{}, fmt.Errorf("actual_enddate before actual_startdate: %w", domain.ErrValidation)
		}
		task.ActualEndDate = &end
	}
	if input.CallFunction != nil {
		task.CallFunction = normalizeOptional(input.CallFunction)
	}

	return s.repo.UpdateTask(ctx, task)
}

// CreateTaskAttribute stores checklist/evidence payload.
func (s *Service) CreateTaskAttribute(ctx context.Context, actor Actor, taskID int64, input CreateTaskAttributeInput) (domain.LeasingTaskAttribute, error) {
	if taskID <= 0 || strings.TrimSpace(input.TasaName) == "" {
		return domain.LeasingTaskAttribute{}, fmt.Errorf("missing required field: %w", domain.ErrValidation)
	}
	task, err := s.repo.FindTaskByID(ctx, taskID)
	if err != nil {
		return domain.LeasingTaskAttribute{}, err
	}

	ownerRole := roleNameByID[task.RoleID]
	if !hasAnyRole(actor, ownerRole, roleAdminCabang, roleSuperAdmin) {
		return domain.LeasingTaskAttribute{}, domain.ErrForbidden
	}

	status := domain.TaskAttributeStatusPending
	if input.TasaStatus != nil {
		status = strings.ToLower(strings.TrimSpace(*input.TasaStatus))
	}
	if _, ok := allowedTaskAttributeStatus[status]; !ok {
		return domain.LeasingTaskAttribute{}, fmt.Errorf("tasa_status invalid: %w", domain.ErrValidation)
	}

	attribute := domain.LeasingTaskAttribute{
		TasaName:   strings.TrimSpace(input.TasaName),
		TasaValue:  normalizeOptional(input.TasaValue),
		TasaStatus: status,
		CreatedAt:  time.Now().UTC().Truncate(time.Second),
	}
	return s.repo.CreateTaskAttribute(ctx, taskID, attribute)
}

func (s *Service) bootstrapContractTasks(ctx context.Context, contractID int64) error {
	templates, err := s.repo.ListTemplateTasks(ctx)
	if err != nil {
		return err
	}
	if len(templates) == 0 {
		return fmt.Errorf("template task not configured: %w", domain.ErrValidation)
	}
	sort.Slice(templates, func(i, j int) bool {
		if templates[i].SequenceNo == templates[j].SequenceNo {
			return templates[i].TetaID < templates[j].TetaID
		}
		return templates[i].SequenceNo < templates[j].SequenceNo
	})

	for _, tmpl := range templates {
		task := domain.LeasingTask{
			TaskName:     tmpl.TetaName,
			Status:       domain.TaskStatusInProgress,
			ContractID:   contractID,
			RoleID:       tmpl.TetaRoleID,
			CreatedAt:    time.Now().UTC().Truncate(time.Second),
			SequenceNo:   tmpl.SequenceNo,
			CallFunction: tmpl.CallFunction,
		}
		createdTask, err := s.repo.CreateTask(ctx, task)
		if err != nil {
			return err
		}

		attrs, err := s.repo.ListTemplateTaskAttributesByTaskID(ctx, tmpl.TetaID)
		if err != nil {
			return err
		}
		for _, tmplAttr := range attrs {
			_, err := s.repo.CreateTaskAttribute(ctx, createdTask.TaskID, domain.LeasingTaskAttribute{
				TasaName:   tmplAttr.TetatName,
				TasaStatus: domain.TaskAttributeStatusPending,
				CreatedAt:  time.Now().UTC().Truncate(time.Second),
			})
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func calculateFinancials(product domain.LeasingProduct, nilaiKendaraan, dpDibayar float64, tenor int) (domain.SimulationResult, error) {
	if tenor < 12 || tenor > 60 {
		return domain.SimulationResult{}, fmt.Errorf("tenor out of range: %w", domain.ErrValidation)
	}
	if nilaiKendaraan <= 0 || dpDibayar <= 0 || dpDibayar >= nilaiKendaraan {
		return domain.SimulationResult{}, fmt.Errorf("nilai kendaraan/dp invalid: %w", domain.ErrValidation)
	}

	dpPersen := (dpDibayar / nilaiKendaraan) * 100
	if dpPersen < product.DPPersenMin || dpPersen > product.DPPersenMax {
		return domain.SimulationResult{}, fmt.Errorf("dp_dibayar out of allowed range %.2f%%-%.2f%%: %w", product.DPPersenMin, product.DPPersenMax, domain.ErrValidation)
	}

	// bunga_flat diperlakukan sebagai persentase flat per tahun.
	pokok := nilaiKendaraan - dpDibayar
	marginTotal := pokok * (product.BungaFlat / 100) * (float64(tenor) / 12)
	totalPinjaman := pokok + marginTotal
	cicilan := totalPinjaman / float64(tenor)

	return domain.SimulationResult{
		NilaiKendaraan:  round2(nilaiKendaraan),
		DPDibayar:       round2(dpDibayar),
		DPPersen:        round2(dpPersen),
		PokokPinjaman:   round2(pokok),
		MarginTotal:     round2(marginTotal),
		TotalPinjaman:   round2(totalPinjaman),
		CicilanPerBulan: round2(cicilan),
		TenorBulan:      tenor,
	}, nil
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

func normalizeOptional(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func currentDateUTC() time.Time {
	return dateOnly(time.Now().UTC())
}

func dateOnly(value time.Time) time.Time {
	t := value.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}

// MapErrorToHTTP maps leasing errors to status and code.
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
