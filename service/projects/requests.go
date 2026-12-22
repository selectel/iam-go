package projects

import (
	"context"
	"net/http"
	"net/url"

	"github.com/selectel/iam-go/iamerrors"
	"github.com/selectel/iam-go/internal/client"
)

const apiVersion = "iam/v1"

// Service is used to communicate with the projects API.
type Service struct {
	baseClient *client.BaseClient
}

// New initialises Service instance with the given client.
func New(baseClient *client.BaseClient) *Service {
	return &Service{
		baseClient: baseClient,
	}
}

// List returns projects of the account.
// The includeDeleted query parameter is sent when ListRequest.IncludeDeleted is set,
// the includeRoles query parameter is sent when ListRequest.IncludeRoles is set.
func (s *Service) List(ctx context.Context, input ListRequest) (*ListResponse, error) {
	path, err := url.JoinPath(apiVersion, "projects")
	if err != nil {
		return nil, iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}

	query := url.Values{}
	if input.IncludeDeleted {
		query.Set("includeDeleted", "true")
	}
	if input.IncludeRoles {
		query.Set("includeRoles", "true")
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

	var projects ListResponse
	err = client.UnmarshalJSON(response, &projects)
	if err != nil {
		return nil, iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}
	return &projects, nil
}
