package search

import (
	"context"
	"net/http"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/selectel/iam-go/iamerrors"
	"github.com/selectel/iam-go/internal/client"
	"github.com/selectel/iam-go/service/roles"
	"github.com/selectel/iam-go/service/s3credentials/search/testdata"
)

func newService() *Service {
	return New(&client.BaseClient{
		HTTPClient: &http.Client{},
		APIUrl:     testdata.TestURL,
		AuthMethod: &client.KeystoneTokenAuth{KeystoneToken: testdata.TestToken},
	})
}

func expectedSearchResponse() *ListResponse {
	return &ListResponse{Credentials: []Credential{
		{
			Name:      "12345",
			ProjectID: "p1",
			AccessKey: "test-access-key",
			User: CredentialUser{
				ID:      "u1",
				Name:    "n",
				Enabled: true,
				Roles:   []roles.Role{{ProjectID: "p1", RoleName: "member", Scope: "project"}},
			},
		},
		{
			Name:      "67890",
			ProjectID: "p1",
			AccessKey: "other-access-key",
			User:      CredentialUser{ID: "u2", Name: "m", Enabled: false, Roles: []roles.Role{}},
		},
	}}
}

type searchFunc func(s *Service, ctx context.Context, input Request) (*ListResponse, error)

func runSearchTests(t *testing.T, resourceURL string, call searchFunc) {
	t.Helper()
	tests := []struct {
		name             string
		input            Request
		prepare          func(t *testing.T)
		expectedResponse *ListResponse
		expectedError    error
		expectedCalls    int
	}{
		{
			name:  "sends only project_id and returns credentials",
			input: Request{ProjectID: "p1"},
			prepare: func(t *testing.T) {
				t.Helper()
				httpmock.RegisterResponder(http.MethodGet, resourceURL, func(r *http.Request) (*http.Response, error) {
					assert.Equal(t, "project_id=p1", r.URL.RawQuery)
					return httpmock.NewStringResponse(http.StatusOK, testdata.TestSearchCredentialsResponse), nil
				})
			},
			expectedResponse: expectedSearchResponse(),
			expectedCalls:    1,
		},
		{
			name:  "sends project_id and user_id",
			input: Request{ProjectID: "p1", UserID: "u1"},
			prepare: func(t *testing.T) {
				t.Helper()
				httpmock.RegisterResponder(http.MethodGet, resourceURL, func(r *http.Request) (*http.Response, error) {
					assert.Equal(t, "p1", r.URL.Query().Get("project_id"))
					assert.Equal(t, "u1", r.URL.Query().Get("user_id"))
					return httpmock.NewStringResponse(http.StatusOK, testdata.TestSearchCredentialsResponse), nil
				})
			},
			expectedResponse: expectedSearchResponse(),
			expectedCalls:    1,
		},
		{
			name:  "forbidden",
			input: Request{ProjectID: "p1"},
			prepare: func(*testing.T) {
				httpmock.RegisterResponder(http.MethodGet, resourceURL,
					httpmock.NewStringResponder(http.StatusForbidden, testdata.TestDoRequestErr))
			},
			expectedError: iamerrors.ErrForbidden,
			expectedCalls: 1,
		},
		{
			name:          "empty projectID",
			input:         Request{UserID: "u1"},
			prepare:       func(*testing.T) {},
			expectedError: iamerrors.ErrProjectIDRequired,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newService()
			httpmock.ActivateNonDefault(s.baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()
			tt.prepare(t)

			actual, err := call(s, context.Background(), tt.input)

			require.ErrorIs(t, err, tt.expectedError)
			assert.Equal(t, tt.expectedResponse, actual)
			assert.Equal(t, tt.expectedCalls, httpmock.GetTotalCallCount())
		})
	}
}

func TestPanelUsers(t *testing.T) {
	runSearchTests(t, testdata.TestURL+"iam/v1/users/credentials", (*Service).PanelUsers)
}

func TestServiceUsers(t *testing.T) {
	runSearchTests(t, testdata.TestURL+"iam/v1/service_users/credentials", (*Service).ServiceUsers)
}
