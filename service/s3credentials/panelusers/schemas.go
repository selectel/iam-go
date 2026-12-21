package panelusers

// CreateResponse represents a created S3 Credential of a Panel User.
// It contains "secret_key" field, which appears only once and only after creating.
type CreateResponse struct {
	Credential
	SecretKey string `json:"secret_key"`
}

// Credential represents basic information about a Credential.
type Credential struct {
	Name      string `json:"name"`
	ProjectID string `json:"project_id"`
	AccessKey string `json:"access_key"`
}

// GetResponse represents an S3 Credential of a Panel User.
type GetResponse struct {
	Credential
}

// ListResponse represents S3 Credentials of a Panel User.
type ListResponse struct {
	Credentials []Credential `json:"credentials"`
}

type createRequest struct {
	Name      string `json:"name,omitempty"`
	ProjectID string `json:"project_id,omitempty"`
}
