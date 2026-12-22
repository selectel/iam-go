package users

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/selectel/iam-go/iamerrors"
	"github.com/selectel/iam-go/internal/client"
	"github.com/selectel/iam-go/service/roles"
	"github.com/selectel/iam-go/service/users/testdata"
)

const (
	// Account scope.
	AccountScope string = "account"

	// Account/Project member.
	Member string = "member"

	usersURL        = "iam/v1/users"
	usersIDURL      = "iam/v1/users/123"
	rolesURL        = "iam/v1/users/123/roles"
	groupsURL       = "iam/v1/users/123/groups"
	accessURL       = "iam/v1/users/123/access"
	resendInviteURL = "iam/v1/users/123/resend_invite"
)

func TestList(t *testing.T) {
	tests := []struct {
		name             string
		prepare          func()
		expectedResponse *ListResponse
		expectedError    error
	}{
		{
			name: "Test List return output",
			prepare: func() {
				httpmock.RegisterResponder(
					http.MethodGet, testdata.TestURL+usersURL, func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(http.StatusOK, testdata.TestListUsersResponse)
						return resp, nil
					})
			},
			expectedResponse: &ListResponse{[]User{
				{
					AuthType:   "local",
					Enabled:    true,
					KeystoneID: "123",
					ID:         "123",
					Roles: []roles.Role{
						{Scope: AccountScope, RoleName: Member},
					},
				},
			}},
			expectedError: nil,
		},
		{
			name: "Test List return error",
			prepare: func() {
				httpmock.RegisterResponder(
					http.MethodGet, testdata.TestURL+usersURL, func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(http.StatusForbidden, testdata.TestDoRequestErr)
						return resp, nil
					})
			},
			expectedResponse: nil,
			expectedError:    iamerrors.ErrForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert := assert.New(t)
			require := require.New(t)

			usersAPI := New(&client.BaseClient{
				HTTPClient: &http.Client{},
				APIUrl:     testdata.TestURL,
				AuthMethod: &client.KeystoneTokenAuth{KeystoneToken: testdata.TestToken},
			})

			httpmock.ActivateNonDefault(usersAPI.baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()

			tt.prepare()

			ctx := context.Background()
			actual, err := usersAPI.List(ctx)

			require.ErrorIs(err, tt.expectedError)

			assert.Equal(tt.expectedResponse, actual)
		})
	}
}

func TestGet(t *testing.T) {
	type args struct {
		userID string
	}
	tests := []struct {
		name             string
		args             args
		prepare          func()
		expectedResponse *GetResponse
		expectedError    error
	}{
		{
			name: "Test Get return output",
			args: args{
				userID: "123",
			},
			prepare: func() {
				httpmock.RegisterResponder(
					http.MethodGet, testdata.TestURL+usersIDURL, func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(http.StatusOK, testdata.TestGetUserResponse)
						return resp, nil
					})
			},
			expectedResponse: &GetResponse{
				User: User{
					AuthType:   "local",
					Enabled:    true,
					KeystoneID: "123",
					ID:         "123",
					Roles: []roles.Role{
						{Scope: AccountScope, RoleName: Member},
					},
				},
				Groups: []Group{
					{Name: "123", ID: "96a60e7b9e9e48308eed46269f9a147b", Roles: []roles.Role{}},
				},
			},
			expectedError: nil,
		},
		{
			name: "Test Get return error",
			args: args{
				userID: "123",
			},
			prepare: func() {
				httpmock.RegisterResponder(
					http.MethodGet, testdata.TestURL+usersIDURL, func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(http.StatusForbidden, testdata.TestDoRequestErr)
						return resp, nil
					})
			},
			expectedResponse: nil,
			expectedError:    iamerrors.ErrForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert := assert.New(t)
			require := require.New(t)

			usersAPI := New(&client.BaseClient{
				HTTPClient: &http.Client{},
				APIUrl:     testdata.TestURL,
				AuthMethod: &client.KeystoneTokenAuth{KeystoneToken: testdata.TestToken},
			})

			httpmock.ActivateNonDefault(usersAPI.baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()

			tt.prepare()

			ctx := context.Background()
			actual, err := usersAPI.Get(ctx, tt.args.userID)

			require.ErrorIs(err, tt.expectedError)

			assert.Equal(tt.expectedResponse, actual)
		})
	}
}

func TestDelete(t *testing.T) {
	type args struct {
		userID string
	}
	tests := []struct {
		name          string
		args          args
		prepare       func()
		expectedError error
	}{
		{
			name: "Test Delete return output",
			args: args{
				userID: "123",
			},
			prepare: func() {
				httpmock.RegisterResponder(
					http.MethodDelete, testdata.TestURL+usersIDURL, func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(http.StatusNoContent, "")
						return resp, nil
					})
			},
			expectedError: nil,
		},
		{
			name: "Test Delete return error",
			args: args{
				userID: "123",
			},
			prepare: func() {
				httpmock.RegisterResponder(
					http.MethodDelete, testdata.TestURL+usersIDURL, func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(http.StatusForbidden, testdata.TestDoRequestErr)
						return resp, nil
					})
			},
			expectedError: iamerrors.ErrForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require := require.New(t)

			usersAPI := New(&client.BaseClient{
				HTTPClient: &http.Client{},
				APIUrl:     testdata.TestURL,
				AuthMethod: &client.KeystoneTokenAuth{KeystoneToken: testdata.TestToken},
			})

			httpmock.ActivateNonDefault(usersAPI.baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()

			tt.prepare()

			ctx := context.Background()
			err := usersAPI.Delete(ctx, tt.args.userID)

			require.ErrorIs(err, tt.expectedError)
		})
	}
}

func TestCreate(t *testing.T) {
	type args struct {
		authType   AuthType
		email      string
		federation Federation
		roles      []roles.Role
	}
	tests := []struct {
		name             string
		args             args
		prepare          func()
		expectedResponse *CreateResponse
		expectedError    error
	}{
		{
			name: "Test Create return output",
			args: args{
				authType: "federated",
				email:    "test@mail",
				federation: Federation{
					ExternalID: "123",
					ID:         "123",
				},
				roles: []roles.Role{
					{Scope: AccountScope, RoleName: Member},
				},
			},
			prepare: func() {
				httpmock.RegisterResponder(
					http.MethodPost, testdata.TestURL+usersURL, func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(http.StatusOK, testdata.TestCreateUserResponse)
						return resp, nil
					})
			},
			expectedResponse: &CreateResponse{
				User: User{
					AuthType: "federated",
					Enabled:  true,
					Federation: &Federation{
						ExternalID: "123",
						ID:         "123",
					},
					ID:         "123",
					KeystoneID: "123",
					Roles: []roles.Role{
						{Scope: AccountScope, RoleName: Member},
					},
				},
			},
			expectedError: nil,
		},
		{
			name: "Test Create return error",
			args: args{
				authType: "federated",
				email:    "test@mail",
				federation: Federation{
					ExternalID: "123",
					ID:         "123",
				},
				roles: []roles.Role{
					{Scope: AccountScope, RoleName: Member},
				},
			},
			prepare: func() {
				httpmock.RegisterResponder(
					http.MethodPost, testdata.TestURL+usersURL, func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(http.StatusForbidden, testdata.TestDoRequestErr)
						return resp, nil
					})
			},
			expectedResponse: nil,
			expectedError:    iamerrors.ErrForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert := assert.New(t)
			require := require.New(t)
			usersAPI := New(&client.BaseClient{
				HTTPClient: &http.Client{},
				APIUrl:     testdata.TestURL,
				AuthMethod: &client.KeystoneTokenAuth{KeystoneToken: testdata.TestToken},
			})

			httpmock.ActivateNonDefault(usersAPI.baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()
			tt.prepare()

			federation := tt.args.federation
			actual, err := usersAPI.Create(context.Background(), CreateRequest{
				AuthType:   tt.args.authType,
				Email:      tt.args.email,
				Federation: &federation,
				Roles:      tt.args.roles,
			})
			require.ErrorIs(err, tt.expectedError)
			assert.Equal(tt.expectedResponse, actual)
		})
	}
}

func TestUpdate(t *testing.T) {
	for _, tt := range []struct {
		name    string
		enabled bool
		body    string
	}{
		{name: "disable", enabled: false, body: `{"enabled":false}`},
		{name: "enable", enabled: true, body: `{"enabled":true}`},
	} {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			usersAPI := New(&client.BaseClient{
				HTTPClient: &http.Client{},
				APIUrl:     testdata.TestURL,
				AuthMethod: &client.KeystoneTokenAuth{KeystoneToken: testdata.TestToken},
			})
			httpmock.ActivateNonDefault(usersAPI.baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()

			httpmock.RegisterResponder(http.MethodPatch, testdata.TestURL+usersIDURL,
				func(r *http.Request) (*http.Response, error) {
					body, err := io.ReadAll(r.Body)
					require.NoError(t, err)
					assert.Equal(t, tt.body, string(body))
					return httpmock.NewStringResponse(http.StatusOK,
						fmt.Sprintf(`{"id":"123","enabled":%t}`, tt.enabled)), nil
				})

			actual, err := usersAPI.Update(context.Background(), "123", UpdateRequest{Enabled: &tt.enabled})
			require.NoError(t, err)
			require.NotNil(t, actual)
			assert.Equal(t, tt.enabled, actual.Enabled)
			assert.Equal(t, "123", actual.ID)
		})
	}

	usersAPI := New(&client.BaseClient{
		HTTPClient: &http.Client{},
		APIUrl:     testdata.TestURL,
		AuthMethod: &client.KeystoneTokenAuth{KeystoneToken: testdata.TestToken},
	})
	httpmock.ActivateNonDefault(usersAPI.baseClient.HTTPClient)
	defer httpmock.DeactivateAndReset()

	_, err := usersAPI.Update(context.Background(), "", UpdateRequest{})
	require.ErrorIs(t, err, iamerrors.ErrUserIDRequired)

	httpmock.RegisterResponder(http.MethodPatch, testdata.TestURL+usersIDURL,
		httpmock.NewStringResponder(http.StatusForbidden, testdata.TestDoRequestErr))
	enabled := true
	_, err = usersAPI.Update(context.Background(), "123", UpdateRequest{Enabled: &enabled})
	require.ErrorIs(t, err, iamerrors.ErrForbidden)
}

func TestResendInvite(t *testing.T) {
	type args struct {
		userID string
	}
	tests := []struct {
		name          string
		args          args
		prepare       func()
		expectedError error
	}{
		{
			name: "Test ResendInvite return nil",
			args: args{
				userID: "123",
			},
			prepare: func() {
				httpmock.RegisterResponder(
					http.MethodPost, testdata.TestURL+resendInviteURL, func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(http.StatusNoContent, "")
						return resp, nil
					})
			},
			expectedError: nil,
		},
		{
			name: "Test ResendInvite return error",
			args: args{
				userID: "123",
			},
			prepare: func() {
				httpmock.RegisterResponder(
					http.MethodPost, testdata.TestURL+resendInviteURL, func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(http.StatusForbidden, testdata.TestDoRequestErr)
						return resp, nil
					})
			},
			expectedError: iamerrors.ErrForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require := require.New(t)

			usersAPI := New(&client.BaseClient{
				HTTPClient: &http.Client{},
				APIUrl:     testdata.TestURL,
				AuthMethod: &client.KeystoneTokenAuth{KeystoneToken: testdata.TestToken},
			})

			httpmock.ActivateNonDefault(usersAPI.baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()

			tt.prepare()

			ctx := context.Background()
			err := usersAPI.ResendInvite(ctx, tt.args.userID)

			require.ErrorIs(err, tt.expectedError)
		})
	}
}

func TestAssignRoles(t *testing.T) {
	type args struct {
		userID string
		roles  []roles.Role
	}
	tests := []struct {
		name          string
		args          args
		prepare       func()
		expectedError error
	}{
		{
			name: "Test AssignRoles return output",
			args: args{
				userID: "123",
				roles: []roles.Role{
					{Scope: AccountScope, RoleName: Member},
				},
			},
			prepare: func() {
				httpmock.RegisterResponder(
					http.MethodPut, testdata.TestURL+rolesURL, func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(http.StatusNoContent, "")
						return resp, nil
					})
			},
			expectedError: nil,
		},
		{
			name: "Test AssignRoles return error",
			args: args{
				userID: "123",
				roles: []roles.Role{
					{Scope: AccountScope, RoleName: Member},
				},
			},
			prepare: func() {
				httpmock.RegisterResponder(
					http.MethodPut, testdata.TestURL+rolesURL, func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(http.StatusForbidden, testdata.TestDoRequestErr)
						return resp, nil
					})
			},
			expectedError: iamerrors.ErrForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require := require.New(t)

			usersAPI := New(&client.BaseClient{
				HTTPClient: &http.Client{},
				APIUrl:     testdata.TestURL,
				AuthMethod: &client.KeystoneTokenAuth{KeystoneToken: testdata.TestToken},
			})

			httpmock.ActivateNonDefault(usersAPI.baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()

			tt.prepare()

			ctx := context.Background()
			err := usersAPI.AssignRoles(ctx, tt.args.userID, tt.args.roles)

			require.ErrorIs(err, tt.expectedError)
		})
	}
}

func TestUnassignRoles(t *testing.T) {
	type args struct {
		userID string
		roles  []roles.Role
	}
	tests := []struct {
		name          string
		args          args
		prepare       func()
		expectedError error
	}{
		{
			name: "Test UnassignRoles return output",
			args: args{
				userID: "123",
				roles: []roles.Role{
					{Scope: AccountScope, RoleName: Member},
				},
			},
			prepare: func() {
				httpmock.RegisterResponder(
					http.MethodDelete, testdata.TestURL+rolesURL, func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(http.StatusNoContent, "")
						return resp, nil
					})
			},
			expectedError: nil,
		},
		{
			name: "Test UnassignRoles return error",
			args: args{
				userID: "123",
				roles: []roles.Role{
					{Scope: AccountScope, RoleName: Member},
				},
			},
			prepare: func() {
				httpmock.RegisterResponder(
					http.MethodDelete, testdata.TestURL+rolesURL, func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(http.StatusForbidden, testdata.TestDoRequestErr)
						return resp, nil
					})
			},
			expectedError: iamerrors.ErrForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require := require.New(t)

			usersAPI := New(&client.BaseClient{
				HTTPClient: &http.Client{},
				APIUrl:     testdata.TestURL,
				AuthMethod: &client.KeystoneTokenAuth{KeystoneToken: testdata.TestToken},
			})

			httpmock.ActivateNonDefault(usersAPI.baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()

			tt.prepare()

			ctx := context.Background()
			err := usersAPI.UnassignRoles(ctx, tt.args.userID, tt.args.roles)

			require.ErrorIs(err, tt.expectedError)
		})
	}
}

func TestAddGroups(t *testing.T) {
	const method = http.MethodPut

	tests := []struct {
		name          string
		userID        string
		groupIDs      []string
		prepare       func()
		expectedError error
		expectedCalls int
	}{
		{
			name:     "Test AddGroups return output",
			userID:   "123",
			groupIDs: []string{"g1", "g2"},
			prepare: func() {
				httpmock.RegisterResponder(
					method, testdata.TestURL+groupsURL, func(r *http.Request) (*http.Response, error) {
						body, err := io.ReadAll(r.Body)
						require.NoError(t, err)
						assert.JSONEq(t, `{"group_ids":["g1","g2"]}`, string(body))

						return httpmock.NewStringResponse(http.StatusNoContent, ""), nil
					})
			},
			expectedCalls: 1,
		},
		{
			name:     "Test AddGroups return not found error",
			userID:   "123",
			groupIDs: []string{"g1"},
			prepare: func() {
				httpmock.RegisterResponder(
					method, testdata.TestURL+groupsURL, func(r *http.Request) (*http.Response, error) {
						return httpmock.NewStringResponse(http.StatusNotFound, testdata.TestUserNotFoundErr), nil
					})
			},
			expectedError: iamerrors.ErrUserNotFound,
			expectedCalls: 1,
		},
		{
			name:          "Test AddGroups return error on empty userID",
			groupIDs:      []string{"g1"},
			prepare:       func() {},
			expectedError: iamerrors.ErrUserIDRequired,
		},
		{
			name:          "Test AddGroups return error on empty groupIDs",
			userID:        "123",
			groupIDs:      []string{},
			prepare:       func() {},
			expectedError: iamerrors.ErrGroupIDsRequired,
		},
		{
			name:          "Test AddGroups return error on nil groupIDs",
			userID:        "123",
			prepare:       func() {},
			expectedError: iamerrors.ErrGroupIDsRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := New(&client.BaseClient{
				HTTPClient: &http.Client{},
				APIUrl:     testdata.TestURL,
				AuthMethod: &client.KeystoneTokenAuth{KeystoneToken: testdata.TestToken},
			})

			httpmock.ActivateNonDefault(api.baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()

			tt.prepare()

			err := api.AddGroups(context.Background(), tt.userID, tt.groupIDs)

			require.ErrorIs(t, err, tt.expectedError)
			assert.Equal(t, tt.expectedCalls, httpmock.GetTotalCallCount())
		})
	}
}

func TestDeleteGroups(t *testing.T) {
	const method = http.MethodDelete

	tests := []struct {
		name          string
		userID        string
		groupIDs      []string
		prepare       func()
		expectedError error
		expectedCalls int
	}{
		{
			name:     "Test DeleteGroups return output",
			userID:   "123",
			groupIDs: []string{"g1", "g2"},
			prepare: func() {
				httpmock.RegisterResponder(
					method, testdata.TestURL+groupsURL, func(r *http.Request) (*http.Response, error) {
						body, err := io.ReadAll(r.Body)
						require.NoError(t, err)
						assert.JSONEq(t, `{"group_ids":["g1","g2"]}`, string(body))

						return httpmock.NewStringResponse(http.StatusNoContent, ""), nil
					})
			},
			expectedCalls: 1,
		},
		{
			name:     "Test DeleteGroups return not found error",
			userID:   "123",
			groupIDs: []string{"g1"},
			prepare: func() {
				httpmock.RegisterResponder(
					method, testdata.TestURL+groupsURL, func(r *http.Request) (*http.Response, error) {
						return httpmock.NewStringResponse(http.StatusNotFound, testdata.TestUserNotFoundErr), nil
					})
			},
			expectedError: iamerrors.ErrUserNotFound,
			expectedCalls: 1,
		},
		{
			name:          "Test DeleteGroups return error on empty userID",
			groupIDs:      []string{"g1"},
			prepare:       func() {},
			expectedError: iamerrors.ErrUserIDRequired,
		},
		{
			name:          "Test DeleteGroups return error on empty groupIDs",
			userID:        "123",
			groupIDs:      []string{},
			prepare:       func() {},
			expectedError: iamerrors.ErrGroupIDsRequired,
		},
		{
			name:          "Test DeleteGroups return error on nil groupIDs",
			userID:        "123",
			prepare:       func() {},
			expectedError: iamerrors.ErrGroupIDsRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := New(&client.BaseClient{
				HTTPClient: &http.Client{},
				APIUrl:     testdata.TestURL,
				AuthMethod: &client.KeystoneTokenAuth{KeystoneToken: testdata.TestToken},
			})

			httpmock.ActivateNonDefault(api.baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()

			tt.prepare()

			err := api.DeleteGroups(context.Background(), tt.userID, tt.groupIDs)

			require.ErrorIs(t, err, tt.expectedError)
			assert.Equal(t, tt.expectedCalls, httpmock.GetTotalCallCount())
		})
	}
}

func TestAccess(t *testing.T) {
	const method = http.MethodPost

	tests := []struct {
		name          string
		userID        string
		input         AccessRequest
		prepare       func(t *testing.T)
		expectedError error
		expectedCalls int
	}{
		{
			name:   "Test Access return output",
			userID: "123",
			input: AccessRequest{
				GroupIDs: []string{"g1"},
				Roles:    []roles.Role{{ProjectID: "p1", RoleName: Member, Scope: "project"}},
			},
			prepare: func(t *testing.T) {
				t.Helper()
				httpmock.RegisterResponder(
					method, testdata.TestURL+accessURL, func(r *http.Request) (*http.Response, error) {
						body, err := io.ReadAll(r.Body)
						require.NoError(t, err)
						assert.JSONEq(t,
							`{"group_ids":["g1"],"roles":[{"project_id":"p1","role_name":"member","scope":"project"}]}`,
							string(body))

						return httpmock.NewStringResponse(http.StatusNoContent, ""), nil
					})
			},
			expectedCalls: 1,
		},
		{
			name:   "Test Access return validation error",
			userID: "123",
			input:  AccessRequest{GroupIDs: []string{"g1"}},
			prepare: func(_ *testing.T) {
				httpmock.RegisterResponder(
					method, testdata.TestURL+accessURL, func(_ *http.Request) (*http.Response, error) {
						return httpmock.NewStringResponse(http.StatusBadRequest,
							`{"code":"REQUEST_VALIDATION_FAILED","message":"invalid"}`), nil
					})
			},
			expectedError: iamerrors.ErrRequestValidationError,
			expectedCalls: 1,
		},
		{
			name:          "Test Access return error on empty userID",
			input:         AccessRequest{GroupIDs: []string{"g1"}},
			prepare:       func(_ *testing.T) {},
			expectedError: iamerrors.ErrUserIDRequired,
		},
		{
			name:          "Test Access return error on empty input",
			userID:        "123",
			input:         AccessRequest{GroupIDs: []string{}},
			prepare:       func(_ *testing.T) {},
			expectedError: iamerrors.ErrInputDataRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := New(&client.BaseClient{
				HTTPClient: &http.Client{},
				APIUrl:     testdata.TestURL,
				AuthMethod: &client.KeystoneTokenAuth{KeystoneToken: testdata.TestToken},
			})

			httpmock.ActivateNonDefault(api.baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()

			tt.prepare(t)

			err := api.Access(context.Background(), tt.userID, tt.input)

			require.ErrorIs(t, err, tt.expectedError)
			assert.Equal(t, tt.expectedCalls, httpmock.GetTotalCallCount())
		})
	}
}
