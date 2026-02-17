package domain

import "context"

// Repository abstracts leasing data for phase 4-5 flows.
type Repository interface {
	ListProducts(ctx context.Context, page, limit int) ([]LeasingProduct, int, error)
	FindProductByID(ctx context.Context, productID int64) (LeasingProduct, error)
	ListTemplateTasks(ctx context.Context) ([]TemplateTask, error)
	ListTemplateTaskAttributesByTaskID(ctx context.Context, templateTaskID int64) ([]TemplateTaskAttribute, error)
	FindMotorBasisByID(ctx context.Context, motorID int64) (MotorBasis, error)
	FindMotorInfoByID(ctx context.Context, motorID int64) (MotorInfo, error)
	FindCustomerInfoByID(ctx context.Context, customerID int64) (CustomerInfo, error)
	SetMotorStatus(ctx context.Context, motorID int64, status string) error

	CreateContract(ctx context.Context, contract Contract) (Contract, error)
	FindContractByID(ctx context.Context, contractID int64) (Contract, error)
	UpdateContract(ctx context.Context, contract Contract) (Contract, error)
	FindContractByIdempotencyKey(ctx context.Context, key string) (Contract, error)
	SaveContractIdempotencyKey(ctx context.Context, key string, contractID int64) error

	CreateContractDocument(ctx context.Context, contractID int64, document ContractDocument) (ContractDocument, error)
	ListContractDocuments(ctx context.Context, contractID int64) ([]ContractDocument, error)

	CreateTask(ctx context.Context, task LeasingTask) (LeasingTask, error)
	FindTaskByID(ctx context.Context, taskID int64) (LeasingTask, error)
	UpdateTask(ctx context.Context, task LeasingTask) (LeasingTask, error)
	ListTasksByContractID(ctx context.Context, contractID int64) ([]LeasingTask, error)

	CreateTaskAttribute(ctx context.Context, taskID int64, attribute LeasingTaskAttribute) (LeasingTaskAttribute, error)
	ListTaskAttributesByTaskID(ctx context.Context, taskID int64) ([]LeasingTaskAttribute, error)
}
