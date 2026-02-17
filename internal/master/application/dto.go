package application

// CreateLocationInput carries create location payload.
type CreateLocationInput struct {
	StreetAddress *string
	PostalCode    *string
	Longitude     *float64
	Latitude      *float64
	KelID         int64
}

// CreateTemplateTaskInput carries create template task payload.
type CreateTemplateTaskInput struct {
	TetaName     string
	TetaRoleID   int64
	Description  *string
	SequenceNo   int
	IsRequired   *bool
	CallFunction *string
}

// CreateTemplateTaskAttributeInput carries create template task attribute payload.
type CreateTemplateTaskAttributeInput struct {
	TaskID        int64
	TetatName     string
	Description   *string
	IsRequired    *bool
	AttributeType string
}
