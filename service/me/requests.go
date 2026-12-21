package me

import (
	"context"
	"net/http"
	"net/url"

	"github.com/selectel/iam-go/iamerrors"
	"github.com/selectel/iam-go/internal/client"
)

const apiVersion = "iam/v1"

// Service is used to communicate with the current user API.
type Service struct {
	baseClient *client.BaseClient
}

// New initialises Service instance with the given client.
func New(baseClient *client.BaseClient) *Service {
	return &Service{
		baseClient: baseClient,
	}
}

// Get returns the current user (the owner of the Keystone token).
func (s *Service) Get(ctx context.Context) (*GetResponse, error) {
	path, err := url.JoinPath(apiVersion, "me")
	if err != nil {
		return nil, iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}

	response, err := s.baseClient.DoRequest(ctx, client.DoRequestInput{
		Body:   nil,
		Method: http.MethodGet,
		Path:   path,
	})
	if err != nil {
		//nolint:wrapcheck // DoRequest already wraps the error.
		return nil, err
	}

	var me GetResponse
	err = client.UnmarshalJSON(response, &me)
	if err != nil {
		return nil, iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}
	return &me, nil
}

// ListGroups returns the groups the current user is a member of.
func (s *Service) ListGroups(ctx context.Context) (*ListGroupsResponse, error) {
	path, err := url.JoinPath(apiVersion, "me", "groups")
	if err != nil {
		return nil, iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}

	response, err := s.baseClient.DoRequest(ctx, client.DoRequestInput{
		Body:   nil,
		Method: http.MethodGet,
		Path:   path,
	})
	if err != nil {
		//nolint:wrapcheck // DoRequest already wraps the error.
		return nil, err
	}

	var groups ListGroupsResponse
	err = client.UnmarshalJSON(response, &groups)
	if err != nil {
		return nil, iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}
	return &groups, nil
}
