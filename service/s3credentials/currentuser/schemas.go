package currentuser

import "github.com/selectel/iam-go/service/s3credentials/schemas"

// CreateResponse represents a created S3 Credential of the current user.
// It contains "secret_key" field, which appears only once and only after creating.
type CreateResponse = schemas.CreateResponse

// Credential represents basic information about a Credential.
type Credential = schemas.Credential

// GetResponse represents an S3 Credential of the current user.
type GetResponse = schemas.GetResponse

// ListResponse represents S3 Credentials of the current user.
type ListResponse = schemas.ListResponse
