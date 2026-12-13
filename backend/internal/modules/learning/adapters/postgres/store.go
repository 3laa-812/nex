package postgres

// Store bundles the learning repositories.
type Store struct {
	Progress *Progress
}

// New returns a Store.
func New() *Store {
	p := &Progress{}
	return &Store{Progress: p}
}
