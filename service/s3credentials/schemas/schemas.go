package schemas

// CreateResponse represents a created S3 Credential.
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

// GetResponse represents a single S3 Credential.
type GetResponse struct {
	Credential
}

// ListResponse represents a list of S3 Credentials.
type ListResponse struct {
	Credentials []Credential `json:"credentials"`
}

// CreateRequest is the request body used to create an S3 Credential.
type CreateRequest struct {
	Name      string `json:"name,omitempty"`
	ProjectID string `json:"project_id,omitempty"`
}
