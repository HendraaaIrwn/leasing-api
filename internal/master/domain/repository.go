package domain

import "context"

// Repository abstracts persistence for master data.
type Repository interface {
	ListProvinces(ctx context.Context) ([]Province, error)
	ListKabupatenByProvID(ctx context.Context, provID int64) ([]Kabupaten, error)
	ListKecamatanByKabID(ctx context.Context, kabID int64) ([]Kecamatan, error)
	ListKelurahanByKecID(ctx context.Context, kecID int64) ([]Kelurahan, error)

	CreateLocation(ctx context.Context, location Location) (Location, error)
	FindLocationByID(ctx context.Context, locationID int64) (Location, error)

	ListTemplateTasks(ctx context.Context) ([]TemplateTask, error)
	CreateTemplateTask(ctx context.Context, task TemplateTask) (TemplateTask, error)
	ListTemplateTaskAttributes(ctx context.Context, taskID int64) ([]TemplateTaskAttribute, error)
	CreateTemplateTaskAttribute(ctx context.Context, taskID int64, attribute TemplateTaskAttribute) (TemplateTaskAttribute, error)
}
