package testdata

const (
	TestToken = "test-token"
	TestURL   = "http://example.org/"
)

const TestGetMeResponse = `{
	"id": "user-id",
	"keystone_id": "keystone-id",
	"auth_type": "federated",
	"federation": {
		"id": "federation-id",
		"external_id": "external-id"
	},
	"roles": [
		{
			"role_name": "member",
			"scope": "account"
		}
	]
}`

const TestListGroupsResponse = `{
	"groups": [
		{
			"id": "group-1",
			"name": "First",
			"description": "First group",
			"roles": [
				{"role_name": "member", "scope": "account"}
			]
		},
		{
			"id": "group-2",
			"name": "Second",
			"description": "Second group",
			"roles": [
				{"project_id": "project-id", "role_name": "reader", "scope": "project"}
			]
		}
	]
}`

const TestUnauthorizedErr = `{
	"code": "AUTH_TOKEN_UNAUTHORIZED",
	"message": "Token is invalid"
}`

const TestDoRequestErr = `{
	"code": "REQUEST_FORBIDDEN",
	"message": "You don't have permission to do this"
}`
