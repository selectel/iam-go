package me

import (
	"github.com/selectel/iam-go/service/roles"
	"github.com/selectel/iam-go/service/users"
)

// GetResponse is a response payload for the GET iam/v1/me endpoint.
type GetResponse struct {
	ID         string            `json:"id"`
	KeystoneID string            `json:"keystone_id"`
	AuthType   users.AuthType    `json:"auth_type"`
	Federation *users.Federation `json:"federation,omitempty"`
	Roles      []roles.Role      `json:"roles"`
}

// ListGroupsResponse is a response payload for the GET iam/v1/me/groups endpoint.
type ListGroupsResponse struct {
	Groups []users.Group `json:"groups"`
}
