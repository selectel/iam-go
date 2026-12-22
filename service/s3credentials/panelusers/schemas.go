package panelusers

import "github.com/selectel/iam-go/service/s3credentials/schemas"

// CreateResponse represents a created S3 Credential of a Panel User.
// It contains "secret_key" field, which appears only once and only after creating.
type CreateResponse = schemas.CreateResponse

// Credential represents basic information about a Credential.
type Credential = schemas.Credential

// GetResponse represents an S3 Credential of a Panel User.
type GetResponse = schemas.GetResponse

// ListResponse represents S3 Credentials of a Panel User.
type ListResponse = schemas.ListResponse
