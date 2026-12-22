package useraccess

import "github.com/selectel/iam-go/service/roles"

type manageRolesRequest struct {
	Roles []roles.Role `json:"roles"`
}

type manageGroupsRequest struct {
	GroupIds []string `json:"group_ids"`
}
