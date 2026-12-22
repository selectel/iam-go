package useraccess

import (
	"bytes"
	"context"
	"encoding/json"
	"net/url"

	"github.com/selectel/iam-go/iamerrors"
	"github.com/selectel/iam-go/internal/client"
	"github.com/selectel/iam-go/service/roles"
)

const apiVersion = "iam/v1"

// ManageRoles sends roles to the roles endpoint of the user. The resource is "users" or "service_users".
func ManageRoles(
	ctx context.Context, baseClient *client.BaseClient, method, resource, userID string, roles []roles.Role,
) error {
	path, err := url.JoinPath(apiVersion, resource, userID, "roles")
	if err != nil {
		return iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}
	body, err := json.Marshal(manageRolesRequest{
		Roles: roles,
	})
	if err != nil {
		return iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}

	_, err = baseClient.DoRequest(ctx, client.DoRequestInput{
		Body:   bytes.NewReader(body),
		Method: method,
		Path:   path,
	})
	if err != nil {
		//nolint:wrapcheck // DoRequest already wraps the error.
		return err
	}

	return nil
}

// ManageGroups sends group IDs to the groups endpoint of the user. The resource is "users" or "service_users".
func ManageGroups(
	ctx context.Context, baseClient *client.BaseClient, method, resource, userID string, groupIDs []string,
) error {
	path, err := url.JoinPath(apiVersion, resource, userID, "groups")
	if err != nil {
		return iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}
	body, err := json.Marshal(manageGroupsRequest{
		GroupIds: groupIDs,
	})
	if err != nil {
		return iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}

	_, err = baseClient.DoRequest(ctx, client.DoRequestInput{
		Body:   bytes.NewReader(body),
		Method: method,
		Path:   path,
	})
	if err != nil {
		//nolint:wrapcheck // DoRequest already wraps the error.
		return err
	}

	return nil
}
