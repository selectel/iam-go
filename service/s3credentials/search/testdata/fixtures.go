package testdata

const (
	TestToken = "test-token"
	TestURL   = "http://example.org/"
)

const TestSearchCredentialsResponse = `{
	"credentials": [{
		"name": "12345",
		"project_id": "p1",
		"access_key": "test-access-key",
		"user": {
			"id": "u1",
			"name": "n",
			"enabled": true,
			"roles": [{
				"project_id": "p1",
				"role_name": "member",
				"scope": "project"
			}]
		}
	}, {
		"name": "67890",
		"project_id": "p1",
		"access_key": "other-access-key",
		"user": {
			"id": "u2",
			"name": "m",
			"enabled": false,
			"roles": []
		}
	}]
}`

const TestDoRequestErr = `{
	"code": "REQUEST_FORBIDDEN",
	"message": "You don't have permission to do this"
}`
