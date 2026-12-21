package saml

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"github.com/selectel/iam-go/iamerrors"
	"github.com/selectel/iam-go/internal/client"
	"github.com/selectel/iam-go/service/federations/saml/certificates"
	"github.com/selectel/iam-go/service/federations/saml/groupmappings"
)

const apiVersion = "v1"

// Service is used to communicate with the Federations API.
type Service struct {
	Certificates  *certificates.Service
	GroupMappings *groupmappings.Service
	baseClient    *client.BaseClient
}

// New Initialises Service with the given client.
func New(baseClient *client.BaseClient) *Service {
	return &Service{
		Certificates:  certificates.New(baseClient),
		GroupMappings: groupmappings.New(baseClient),
		baseClient:    baseClient,
	}
}

// List returns a list of Federations for the account.
func (s *Service) List(ctx context.Context) (*ListResponse, error) {
	path, err := url.JoinPath(apiVersion, "federations", "saml")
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

	var federations ListResponse
	err = client.UnmarshalJSON(response, &federations)
	if err != nil {
		return nil, iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}
	return &federations, nil
}

// Get returns an info of Federation with federationID.
func (s *Service) Get(ctx context.Context, federationID string) (*GetResponse, error) {
	var federation GetResponse
	err := s.getFederationResource(ctx, federationID, nil, &federation)
	if err != nil {
		return nil, err
	}
	return &federation, nil
}

// Exists checks that Federation with federationID exists.
func (s *Service) Exists(ctx context.Context, federationID string) (bool, error) {
	if federationID == "" {
		return false, iamerrors.Error{Err: iamerrors.ErrFederationIDRequired, Desc: "No federationID was provided."}
	}

	path, err := url.JoinPath(apiVersion, "federations", "saml", federationID)
	if err != nil {
		return false, iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}

	_, err = s.baseClient.DoRequest(ctx, client.DoRequestInput{
		Body:   nil,
		Method: http.MethodHead,
		Path:   path,
	})
	if err != nil {
		if errors.Is(err, iamerrors.ErrFederationNotFound) || errors.Is(err, iamerrors.ErrNotFound) {
			return false, nil
		}

		//nolint:wrapcheck // DoRequest already wraps the error.
		return false, err
	}

	return true, nil
}

// Preview returns preview information of Federation using federationID or alias.
// It uses the common federations preview endpoint; federationID may be an ID or an alias.
func (s *Service) Preview(ctx context.Context, federationID string) (*FederationPreview, error) {
	if federationID == "" {
		return nil, iamerrors.Error{Err: iamerrors.ErrFederationIDRequired, Desc: "No federationID was provided."}
	}

	path, err := url.JoinPath(apiVersion, "federations", federationID, "preview")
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

	var preview FederationPreview

	err = client.UnmarshalJSON(response, &preview)
	if err != nil {
		return nil, iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}

	return &preview, nil
}

// Create creates a new Federation.
func (s *Service) Create(ctx context.Context, input CreateRequest) (*CreateResponse, error) {
	if input.Name == "" {
		return nil, iamerrors.Error{
			Err:  iamerrors.ErrFederationNameRequired,
			Desc: "No Name for Federation was provided.",
		}
	}
	if input.Issuer == "" {
		return nil, iamerrors.Error{
			Err:  iamerrors.ErrFederationIssuerRequired,
			Desc: "No Issuer for Federation was provided.",
		}
	}
	if input.SSOUrl == "" {
		return nil, iamerrors.Error{
			Err:  iamerrors.ErrFederationSSOURLRequired,
			Desc: "No SSO URL for Federation was provided.",
		}
	}
	if input.SessionMaxAgeHours == 0 {
		return nil, iamerrors.Error{
			Err:  iamerrors.ErrFederationMaxAgeHoursRequired,
			Desc: "No Max Age Hours for Federation was provided.",
		}
	}

	path, err := url.JoinPath(apiVersion, "federations", "saml")
	if err != nil {
		return nil, iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}

	body, err := json.Marshal(input)
	if err != nil {
		return nil, iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}

	response, err := s.baseClient.DoRequest(ctx, client.DoRequestInput{
		Body:   bytes.NewReader(body),
		Method: http.MethodPost,
		Path:   path,
	})
	if err != nil {
		//nolint:wrapcheck // DoRequest already wraps the error.
		return nil, err
	}

	var federation CreateResponse
	err = client.UnmarshalJSON(response, &federation)
	if err != nil {
		return nil, iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}
	return &federation, nil
}

// Update updates existing Federation.
func (s *Service) Update(ctx context.Context, federationID string, input UpdateRequest) error {
	if federationID == "" {
		return iamerrors.Error{Err: iamerrors.ErrFederationIDRequired, Desc: "No federationID was provided."}
	}

	path, err := url.JoinPath(apiVersion, "federations", "saml", federationID)
	if err != nil {
		return iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}

	body, err := json.Marshal(input)
	if err != nil {
		return iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}

	_, err = s.baseClient.DoRequest(ctx, client.DoRequestInput{
		Body:   bytes.NewReader(body),
		Method: http.MethodPatch,
		Path:   path,
	})
	if err != nil {
		//nolint:wrapcheck // DoRequest already wraps the error.
		return err
	}

	return nil
}

// Delete deletes a Federation from the account.
func (s *Service) Delete(ctx context.Context, federationID string) error {
	if federationID == "" {
		return iamerrors.Error{Err: iamerrors.ErrFederationIDRequired, Desc: "No federationID was provided."}
	}

	path, err := url.JoinPath(apiVersion, "federations", "saml", federationID)
	if err != nil {
		return iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}

	_, err = s.baseClient.DoRequest(ctx, client.DoRequestInput{
		Body:   nil,
		Method: http.MethodDelete,
		Path:   path,
	})
	if err != nil {
		//nolint:wrapcheck // DoRequest already wraps the error.
		return err
	}

	return nil
}

func (s *Service) getFederationResource(
	ctx context.Context, federationID string, segments []string, output interface{},
) error {
	if federationID == "" {
		return iamerrors.Error{Err: iamerrors.ErrFederationIDRequired, Desc: "No federationID was provided."}
	}

	pathSegments := append([]string{apiVersion, "federations", "saml", federationID}, segments...)

	path, err := url.JoinPath(pathSegments[0], pathSegments[1:]...)
	if err != nil {
		return iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}

	response, err := s.baseClient.DoRequest(ctx, client.DoRequestInput{
		Body:   nil,
		Method: http.MethodGet,
		Path:   path,
	})
	if err != nil {
		//nolint:wrapcheck // DoRequest already wraps the error.
		return err
	}

	err = client.UnmarshalJSON(response, output)
	if err != nil {
		return iamerrors.Error{Err: iamerrors.ErrInternalAppError, Desc: err.Error()}
	}

	return nil
}
