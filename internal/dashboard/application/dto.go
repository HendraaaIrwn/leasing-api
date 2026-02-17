package application

// Actor carries request identity context into dashboard use case.
type Actor struct {
	UserID int64
	Roles  []string
}
