package liquibase

// ChangesetStatus represents the status of an executed changeset
type ChangesetStatus struct {
	ID           string
	Author       string
	Filename     string
	DateExecuted interface{}
	ExecType     string
	Description  string
}
