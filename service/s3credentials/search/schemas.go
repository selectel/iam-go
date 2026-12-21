package search

import "github.com/selectel/iam-go/service/roles"

// Request contains parameters of an S3 Credentials search.
type Request struct {
	// ProjectID is a required ID of the project to search in.
	ProjectID string
	// UserID is an optional ID of the user to narrow the search to.
	UserID string
}

// Credential represents an S3 Credential with its owner.
type Credential struct {
	Name      string         `json:"name"`
	ProjectID string         `json:"project_id"`
	AccessKey string         `json:"access_key"`
	User      CredentialUser `json:"user"`
}

// CredentialUser represents the owner of an S3 Credential.
type CredentialUser struct {
	ID      string       `json:"id"`
	Name    string       `json:"name"`
	Enabled bool         `json:"enabled"`
	Roles   []roles.Role `json:"roles"`
}

// ListResponse represents found S3 Credentials.
type ListResponse struct {
	Credentials []Credential `json:"credentials"`
}
