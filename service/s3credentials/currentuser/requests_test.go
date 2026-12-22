package currentuser

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/selectel/iam-go/iamerrors"
	"github.com/selectel/iam-go/internal/client"
	"github.com/selectel/iam-go/service/s3credentials/currentuser/testdata"
)

const (
	listURL = testdata.TestURL + "iam/v1/users/me/credentials"
	itemURL = testdata.TestURL + "iam/v1/users/me/credentials/ak"
)

func newService() *Service {
	return New(&client.BaseClient{
		HTTPClient: &http.Client{},
		APIUrl:     testdata.TestURL,
		AuthMethod: &client.KeystoneTokenAuth{KeystoneToken: testdata.TestToken},
	})
}

func notFound(*http.Request) (*http.Response, error) {
	return httpmock.NewStringResponse(http.StatusNotFound, testdata.TestCredentialNotFoundErr), nil
}

func TestList(t *testing.T) {
	tests := []struct {
		name             string
		prepare          func(t *testing.T)
		expectedResponse *ListResponse
		expectedError    error
		expectedCalls    int
	}{
		{
			name: "returns credentials",
			prepare: func(*testing.T) {
				httpmock.RegisterResponder(http.MethodGet, listURL,
					httpmock.NewStringResponder(http.StatusOK, testdata.TestListCredentialsResponse))
			},
			expectedResponse: &ListResponse{Credentials: []Credential{
				{Name: "12345", ProjectID: "test-project", AccessKey: "test-access-key"},
			}},
			expectedCalls: 1,
		},
		{
			name: "credentials not found",
			prepare: func(*testing.T) {
				httpmock.RegisterResponder(http.MethodGet, listURL, notFound)
			},
			expectedError: iamerrors.ErrCredentialNotFound,
			expectedCalls: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newService()
			httpmock.ActivateNonDefault(s.baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()
			tt.prepare(t)

			actual, err := s.List(context.Background())

			require.ErrorIs(t, err, tt.expectedError)
			assert.Equal(t, tt.expectedResponse, actual)
			assert.Equal(t, tt.expectedCalls, httpmock.GetTotalCallCount())
		})
	}
}

func TestGet(t *testing.T) {
	tests := []struct {
		name             string
		accessKey        string
		prepare          func(t *testing.T)
		expectedResponse *GetResponse
		expectedError    error
		expectedCalls    int
	}{
		{
			name:      "returns credential",
			accessKey: "ak",
			prepare: func(*testing.T) {
				httpmock.RegisterResponder(http.MethodGet, itemURL,
					httpmock.NewStringResponder(http.StatusOK, testdata.TestGetCredentialResponse))
			},
			expectedResponse: &GetResponse{Credential: Credential{
				Name: "12345", ProjectID: "test-project", AccessKey: "test-access-key",
			}},
			expectedCalls: 1,
		},
		{
			name:      "credential not found",
			accessKey: "ak",
			prepare: func(*testing.T) {
				httpmock.RegisterResponder(http.MethodGet, itemURL, notFound)
			},
			expectedError: iamerrors.ErrCredentialNotFound,
			expectedCalls: 1,
		},
		{
			name:          "empty accessKey",
			prepare:       func(*testing.T) {},
			expectedError: iamerrors.ErrCredentialAccessKeyRequired,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newService()
			httpmock.ActivateNonDefault(s.baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()
			tt.prepare(t)

			actual, err := s.Get(context.Background(), tt.accessKey)

			require.ErrorIs(t, err, tt.expectedError)
			assert.Equal(t, tt.expectedResponse, actual)
			assert.Equal(t, tt.expectedCalls, httpmock.GetTotalCallCount())
		})
	}
}

func TestCreate(t *testing.T) {
	tests := []struct {
		name             string
		credName         string
		projectID        string
		prepare          func(t *testing.T)
		expectedResponse *CreateResponse
		expectedError    error
		expectedCalls    int
	}{
		{
			name:      "creates credential",
			credName:  "n",
			projectID: "p",
			prepare: func(t *testing.T) {
				t.Helper()
				httpmock.RegisterResponder(http.MethodPost, listURL, func(r *http.Request) (*http.Response, error) {
					body, err := io.ReadAll(r.Body)
					require.NoError(t, err)
					assert.JSONEq(t, `{"name":"n","project_id":"p"}`, string(body))
					return httpmock.NewStringResponse(http.StatusCreated, testdata.TestCreateCredentialResponse), nil
				})
			},
			expectedResponse: &CreateResponse{
				Credential: Credential{Name: "12345", ProjectID: "test-project", AccessKey: "test-access-key"},
				SecretKey:  "test-secret-key",
			},
			expectedCalls: 1,
		},
		{
			name:      "credentials not found",
			credName:  "n",
			projectID: "p",
			prepare: func(*testing.T) {
				httpmock.RegisterResponder(http.MethodPost, listURL, notFound)
			},
			expectedError: iamerrors.ErrCredentialNotFound,
			expectedCalls: 1,
		},
		{
			name:          "empty name",
			projectID:     "p",
			prepare:       func(*testing.T) {},
			expectedError: iamerrors.ErrCredentialNameRequired,
		},
		{
			name:          "empty projectID",
			credName:      "n",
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

			actual, err := s.Create(context.Background(), tt.credName, tt.projectID)

			require.ErrorIs(t, err, tt.expectedError)
			assert.Equal(t, tt.expectedResponse, actual)
			assert.Equal(t, tt.expectedCalls, httpmock.GetTotalCallCount())
		})
	}
}

func TestDelete(t *testing.T) {
	tests := []struct {
		name          string
		accessKey     string
		prepare       func(t *testing.T)
		expectedError error
		expectedCalls int
	}{
		{
			name:      "deletes credential",
			accessKey: "ak",
			prepare: func(*testing.T) {
				httpmock.RegisterResponder(http.MethodDelete, itemURL,
					httpmock.NewStringResponder(http.StatusNoContent, ""))
			},
			expectedCalls: 1,
		},
		{
			name:      "credential not found",
			accessKey: "ak",
			prepare: func(*testing.T) {
				httpmock.RegisterResponder(http.MethodDelete, itemURL, notFound)
			},
			expectedError: iamerrors.ErrCredentialNotFound,
			expectedCalls: 1,
		},
		{
			name:          "empty accessKey",
			prepare:       func(*testing.T) {},
			expectedError: iamerrors.ErrCredentialAccessKeyRequired,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newService()
			httpmock.ActivateNonDefault(s.baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()
			tt.prepare(t)

			err := s.Delete(context.Background(), tt.accessKey)

			require.ErrorIs(t, err, tt.expectedError)
			assert.Equal(t, tt.expectedCalls, httpmock.GetTotalCallCount())
		})
	}
}
