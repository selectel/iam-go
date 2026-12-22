package s3credentials

import "github.com/selectel/iam-go/service/s3credentials/schemas"

// CreateResponse represents a created S3 Credential of a Service User.
// It contains "secret_key" field, which appears only once and only after creating.
type CreateResponse = schemas.CreateResponse

// Credential represents basic information about a Credential.
type Credential = schemas.Credential

// ListResponse represents S3 Credentials of a Service User.
type ListResponse = schemas.ListResponse
