package projects

import (
	"context"
	"net/http"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/selectel/iam-go/iamerrors"
	"github.com/selectel/iam-go/internal/client"
	"github.com/selectel/iam-go/service/projects/testdata"
)

const projectsURL = "iam/v1/projects"

func newTestService() *Service {
	return New(&client.BaseClient{
		HTTPClient: &http.Client{},
		APIUrl:     testdata.TestURL,
		AuthMethod: &client.KeystoneTokenAuth{KeystoneToken: testdata.TestToken},
	})
}

func TestList(t *testing.T) {
	allProjects := &ListResponse{Projects: []Project{
		{
			ID:          "project-1",
			Name:        "First",
			Description: "First project",
			DomainID:    "domain-id",
			DomainName:  "domain-name",
			Roles:       []string{},
		},
		{
			ID:          "project-2",
			Name:        "Second",
			Description: "Second project",
			DomainID:    "domain-id",
			DomainName:  "domain-name",
			IsDeleted:   true,
			DeletedAt:   "2026-12-01T10:00:00Z",
			Roles:       []string{"member"},
		},
	}}

	tests := []struct {
		name             string
		input            ListRequest
		status           int
		body             string
		expectedRawQuery string
		expectedResponse *ListResponse
		expectedError    error
	}{
		{
			name:             "return projects without query",
			input:            ListRequest{},
			status:           http.StatusOK,
			body:             testdata.TestListProjectsResponse,
			expectedRawQuery: "",
			expectedResponse: allProjects,
		},
		{
			name:             "send includeDeleted only",
			input:            ListRequest{IncludeDeleted: true},
			status:           http.StatusOK,
			body:             testdata.TestListProjectsResponse,
			expectedRawQuery: "includeDeleted=true",
			expectedResponse: allProjects,
		},
		{
			name:             "send includeDeleted and includeRoles",
			input:            ListRequest{IncludeDeleted: true, IncludeRoles: true},
			status:           http.StatusOK,
			body:             testdata.TestListProjectsResponse,
			expectedRawQuery: "includeDeleted=true&includeRoles=true",
			expectedResponse: allProjects,
		},
		{
			name:             "return validation error",
			input:            ListRequest{},
			status:           http.StatusBadRequest,
			body:             testdata.TestValidationErr,
			expectedRawQuery: "",
			expectedError:    iamerrors.ErrRequestValidationError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert := assert.New(t)
			require := require.New(t)

			projectsAPI := newTestService()

			httpmock.ActivateNonDefault(projectsAPI.baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()

			httpmock.RegisterResponder(
				http.MethodGet, testdata.TestURL+projectsURL, func(r *http.Request) (*http.Response, error) {
					assert.Equal(testdata.TestToken, r.Header.Get("X-Auth-Token"))
					assert.Equal(tt.expectedRawQuery, r.URL.RawQuery)
					return httpmock.NewStringResponse(tt.status, tt.body), nil
				})

			actual, err := projectsAPI.List(context.Background(), tt.input)
			require.ErrorIs(err, tt.expectedError)
			assert.Equal(tt.expectedResponse, actual)
		})
	}
}
