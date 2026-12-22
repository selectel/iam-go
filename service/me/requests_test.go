package me

import (
	"context"
	"net/http"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/selectel/iam-go/iamerrors"
	"github.com/selectel/iam-go/internal/client"
	"github.com/selectel/iam-go/service/me/testdata"
	"github.com/selectel/iam-go/service/roles"
	"github.com/selectel/iam-go/service/users"
)

const (
	meURL       = "iam/v1/me"
	meGroupsURL = "iam/v1/me/groups"
)

func newTestService() *Service {
	return New(&client.BaseClient{
		HTTPClient: &http.Client{},
		APIUrl:     testdata.TestURL,
		AuthMethod: &client.KeystoneTokenAuth{KeystoneToken: testdata.TestToken},
	})
}

func TestGet(t *testing.T) {
	tests := []struct {
		name             string
		prepare          func(t *testing.T)
		expectedResponse *GetResponse
		expectedError    error
	}{
		{
			name: "return federated user",
			prepare: func(t *testing.T) {
				t.Helper()
				httpmock.RegisterResponder(
					http.MethodGet, testdata.TestURL+meURL, func(r *http.Request) (*http.Response, error) {
						assert.Equal(t, testdata.TestToken, r.Header.Get("X-Auth-Token"))
						return httpmock.NewStringResponse(http.StatusOK, testdata.TestGetMeResponse), nil
					})
			},
			expectedResponse: &GetResponse{
				ID:         "user-id",
				KeystoneID: "keystone-id",
				AuthType:   users.Federated,
				Federation: &users.Federation{ID: "federation-id", ExternalID: "external-id"},
				Roles:      []roles.Role{{RoleName: "member", Scope: "account"}},
			},
		},
		{
			name: "return unauthorized error",
			prepare: func(_ *testing.T) {
				httpmock.RegisterResponder(
					http.MethodGet, testdata.TestURL+meURL, func(r *http.Request) (*http.Response, error) {
						return httpmock.NewStringResponse(http.StatusUnauthorized, testdata.TestUnauthorizedErr), nil
					})
			},
			expectedError: iamerrors.ErrAuthTokenUnathorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert := assert.New(t)
			require := require.New(t)

			meAPI := newTestService()

			httpmock.ActivateNonDefault(meAPI.baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()

			tt.prepare(t)

			actual, err := meAPI.Get(context.Background())
			require.ErrorIs(err, tt.expectedError)
			assert.Equal(tt.expectedResponse, actual)
		})
	}
}

func TestListGroups(t *testing.T) {
	tests := []struct {
		name             string
		prepare          func(t *testing.T)
		expectedResponse *ListGroupsResponse
		expectedError    error
	}{
		{
			name: "return groups",
			prepare: func(t *testing.T) {
				t.Helper()
				httpmock.RegisterResponder(
					http.MethodGet, testdata.TestURL+meGroupsURL, func(r *http.Request) (*http.Response, error) {
						assert.Equal(t, testdata.TestToken, r.Header.Get("X-Auth-Token"))
						return httpmock.NewStringResponse(http.StatusOK, testdata.TestListGroupsResponse), nil
					})
			},
			expectedResponse: &ListGroupsResponse{Groups: []users.Group{
				{
					ID:          "group-1",
					Name:        "First",
					Description: "First group",
					Roles:       []roles.Role{{RoleName: "member", Scope: "account"}},
				},
				{
					ID:          "group-2",
					Name:        "Second",
					Description: "Second group",
					Roles:       []roles.Role{{ProjectID: "project-id", RoleName: "reader", Scope: "project"}},
				},
			}},
		},
		{
			name: "return forbidden error",
			prepare: func(_ *testing.T) {
				httpmock.RegisterResponder(
					http.MethodGet, testdata.TestURL+meGroupsURL, func(r *http.Request) (*http.Response, error) {
						return httpmock.NewStringResponse(http.StatusForbidden, testdata.TestDoRequestErr), nil
					})
			},
			expectedError: iamerrors.ErrForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert := assert.New(t)
			require := require.New(t)

			meAPI := newTestService()

			httpmock.ActivateNonDefault(meAPI.baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()

			tt.prepare(t)

			actual, err := meAPI.ListGroups(context.Background())
			require.ErrorIs(err, tt.expectedError)
			assert.Equal(tt.expectedResponse, actual)
		})
	}
}
