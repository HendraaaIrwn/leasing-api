package application

// Actor carries request identity context into inbox use case.
type Actor struct {
	UserID int64
	Roles  []string
}
