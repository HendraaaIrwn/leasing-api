package domain

import "context"

// Repository abstracts dealer persistence.
type Repository interface {
	ListMotorTypes(ctx context.Context) ([]MotorType, error)
	ListMotors(ctx context.Context, filter MotorFilter, page, limit int) ([]Motor, int, error)
	CreateMotor(ctx context.Context, motor Motor) (Motor, error)
	FindMotorByID(ctx context.Context, motorID int64) (Motor, error)
	UpdateMotor(ctx context.Context, motor Motor) (Motor, error)
	ListMotorAssets(ctx context.Context, motorID int64) ([]MotorAsset, error)
	CreateMotorAsset(ctx context.Context, motorID int64, asset MotorAsset) (MotorAsset, error)

	CreateCustomer(ctx context.Context, customer Customer) (Customer, error)
	FindCustomerByID(ctx context.Context, customerID int64) (Customer, error)
}
