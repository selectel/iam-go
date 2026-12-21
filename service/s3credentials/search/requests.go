package search

import (
	"context"
	"net/http"
	"net/url"

	"github.com/selectel/iam-go/iamerrors"
	"github.com/selectel/iam-go/internal/client"
)

const apiVersion = "iam/v1"

// Service is used to communicate with the S3 Credentials search API.
type Service struct {
	baseClient *client.BaseClient
}

// New initialises Service instance with the given client.
func New(baseClient *client.BaseClient) *Service {
	return &Service{
		baseClient: baseClient,
	}
}

// PanelUsers searches S3 Credentials of Panel Users in the given project.
// The user_id query parameter is sent only when Request.UserID is set.
func (s *Service) PanelUsers(ctx context.Context, input Request) (*ListResponse, error) {
	return s.search(ctx, "users", input)
}

// ServiceUsers searches S3 Credentials of Service Users in the given project.
// The user_id query parameter is sent only when Request.UserID is set.
func (s *Service) ServiceUsers(ctx context.Context, input Request) (*ListResponse, error) {
	return s.search(ctx, "service_users", input)
}

func (s *Service) search(ctx context.Context, resource string, input Request) (*ListResponse, error) {
	if input.ProjectID == "" {
		return nil, iamerrors.Error{Err: iamerrors.ErrProjectIDRequired, Desc: "No projectID was provided."}
	}

	path, err := url.JoinPath(apiVersion, resource, "credentials")
	if err != nil {
		return nil, iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}

	query := url.Values{}
	query.Set("project_id", input.ProjectID)
	if input.UserID != "" {
		query.Set("user_id", input.UserID)
	}

	response, err := s.baseClient.DoRequest(ctx, client.DoRequestInput{
		Body:   nil,
		Method: http.MethodGet,
		Path:   path,
		Query:  query,
	})
	if err != nil {
		//nolint:wrapcheck // DoRequest already wraps the error.
		return nil, err
	}

	var credentials ListResponse
	err = client.UnmarshalJSON(response, &credentials)
	if err != nil {
		return nil, iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}
	return &credentials, nil
}
