package s3credentials

import (
	"context"

	"github.com/selectel/iam-go/internal/client"
	"github.com/selectel/iam-go/service/s3credentials/currentuser"
	"github.com/selectel/iam-go/service/s3credentials/panelusers"
	"github.com/selectel/iam-go/service/s3credentials/search"
	"github.com/selectel/iam-go/service/s3credentials/serviceusers"
)

// Service is used to communicate with the S3 Credentials API.
type Service struct {
	baseClient *client.BaseClient

	// ServiceUsers manages S3 Credentials of Service Users.
	ServiceUsers *serviceusers.Service
	// PanelUsers manages S3 Credentials of Panel Users.
	PanelUsers *panelusers.Service
	// CurrentUser manages S3 Credentials of the current user.
	CurrentUser *currentuser.Service
	// Search searches S3 Credentials by project and user.
	Search *search.Service
}

// New initialises Service instance with the given client.
func New(baseClient *client.BaseClient) *Service {
	return &Service{
		baseClient:   baseClient,
		ServiceUsers: serviceusers.New(baseClient),
		PanelUsers:   panelusers.New(baseClient),
		CurrentUser:  currentuser.New(baseClient),
		Search:       search.New(baseClient),
	}
}

// List returns a list of S3 Credentials for the given user.
//
// Deprecated: use ServiceUsers.List.
func (s *Service) List(ctx context.Context, userID string) (*ListResponse, error) {
	//nolint:wrapcheck // ServiceUsers already wraps the error.
	return s.ServiceUsers.List(ctx, userID)
}

// Create creates a new S3 Credentials for the given user.
//
// Deprecated: use ServiceUsers.Create.
func (s *Service) Create(ctx context.Context, userID, name, projectID string) (*CreateResponse, error) {
	//nolint:wrapcheck // ServiceUsers already wraps the error.
	return s.ServiceUsers.Create(ctx, userID, name, projectID)
}

// Delete deletes an S3 Credentials for the given user.
//
// Deprecated: use ServiceUsers.Delete.
func (s *Service) Delete(ctx context.Context, userID, accessKey string) error {
	//nolint:wrapcheck // ServiceUsers already wraps the error.
	return s.ServiceUsers.Delete(ctx, userID, accessKey)
}
