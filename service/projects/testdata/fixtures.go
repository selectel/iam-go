package testdata

const (
	TestToken = "test-token"
	TestURL   = "http://example.org/"
)

const TestListProjectsResponse = `{
	"projects": [
		{
			"id": "project-1",
			"name": "First",
			"description": "First project",
			"domain_id": "domain-id",
			"domain_name": "domain-name",
			"is_deleted": false,
			"deleted_at": "",
			"roles": []
		},
		{
			"id": "project-2",
			"name": "Second",
			"description": "Second project",
			"domain_id": "domain-id",
			"domain_name": "domain-name",
			"is_deleted": true,
			"deleted_at": "2026-12-01T10:00:00Z",
			"roles": ["member"]
		}
	]
}`

const TestValidationErr = `{
	"code": "REQUEST_VALIDATION_FAILED",
	"message": "Request is invalid"
}`
