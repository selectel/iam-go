package testdata

const (
	TestToken = "test-token"
	TestURL   = "http://example.org/"
)

const TestListCredentialsResponse = `{
	"credentials": [{
		"name": "12345",
		"project_id": "test-project",
		"access_key": "test-access-key"
	}]
}`

const TestGetCredentialResponse = `{
	"name": "12345",
	"project_id": "test-project",
	"access_key": "test-access-key"
}`

const TestCreateCredentialResponse = `{
	"name": "12345",
	"project_id": "test-project",
	"access_key": "test-access-key",
	"secret_key": "test-secret-key"
}`

const TestCredentialNotFoundErr = `{
	"code": "CRED_NOT_FOUND",
	"message": "Credential not found"
}`
