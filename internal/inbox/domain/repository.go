package domain

import "context"

// Repository abstracts data source for inbox and progress queries.
type Repository interface {
	ListInboxContracts(ctx context.Context) ([]Contract, error)
	FindInboxContractByID(ctx context.Context, contractID int64) (Contract, error)
	FindInboxCustomerByID(ctx context.Context, customerID int64) (Customer, error)
	FindInboxMotorByID(ctx context.Context, motorID int64) (Motor, error)
	FindInboxProductByID(ctx context.Context, productID int64) (Product, error)
	ListInboxTasksByContractID(ctx context.Context, contractID int64) ([]Task, error)
}
