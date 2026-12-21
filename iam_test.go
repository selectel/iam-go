package iam

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/selectel/iam-go/iamerrors"
	baseclient "github.com/selectel/iam-go/internal/client"
	"github.com/selectel/iam-go/service/federations/oidc"
	"github.com/selectel/iam-go/service/federations/saml"
	"github.com/selectel/iam-go/service/groups"
	"github.com/selectel/iam-go/service/me"
	"github.com/selectel/iam-go/service/projects"
	"github.com/selectel/iam-go/service/roles"
	"github.com/selectel/iam-go/service/s3credentials"
	"github.com/selectel/iam-go/service/serviceusers"
	"github.com/selectel/iam-go/service/users"
)

const (
	testToken = "test-token"
	testURL   = "http://example.org/"
)

//nolint:funlen // This is a test function.
func TestNew(t *testing.T) {
	type args struct {
		opts []Option
	}
	tests := []struct {
		name               string
		args               args
		expectedClient     func() *Client
		expectedBaseClient *baseclient.BaseClient
		expectedError      error
	}{
		{
			name: "Test NewIAMClientV1 only with TokenAuth and APIUrl",
			args: args{
				opts: []Option{
					WithAPIUrl(testURL),
					WithAuthOpts(&AuthOpts{
						KeystoneToken: testToken,
					}),
				},
			},
			expectedClient: func() *Client {
				baseClient := &baseclient.BaseClient{
					HTTPClient: &http.Client{
						Timeout:   defaultHTTPTimeout * time.Second,
						Transport: newHTTPTransport(),
					},
					APIUrl:     testURL,
					AuthMethod: &baseclient.KeystoneTokenAuth{KeystoneToken: testToken},
					UserAgent:  appName + "/" + findModuleVersion(),
				}
				return &Client{
					authOpts: &AuthOpts{
						KeystoneToken: testToken,
					},
					baseClient:      baseClient,
					Users:           users.New(baseClient),
					ServiceUsers:    serviceusers.New(baseClient),
					Groups:          groups.New(baseClient),
					Roles:           roles.New(baseClient),
					Me:              me.New(baseClient),
					Projects:        projects.New(baseClient),
					S3Credentials:   s3credentials.New(baseClient),
					SAMLFederations: saml.New(baseClient),
					OIDCFederations: oidc.New(baseClient),
				}
			},
			expectedError: nil,
		},
		{
			name: "Test NewIAMClientV1 only with APIUrl",
			args: args{
				opts: []Option{
					WithAPIUrl(testURL),
				},
			},
			expectedClient: nil,
			expectedError:  iamerrors.ErrClientNoAuthOpts,
		},
		{
			name: "Test NewIAMClientV1 only with TokenAuth",
			args: args{
				opts: []Option{
					WithAuthOpts(&AuthOpts{
						KeystoneToken: testToken,
					}),
				},
			},
			expectedClient: func() *Client {
				baseClient := &baseclient.BaseClient{
					HTTPClient: &http.Client{
						Timeout:   defaultHTTPTimeout * time.Second,
						Transport: newHTTPTransport(),
					},
					APIUrl:     defaultIAMApiURL,
					AuthMethod: &baseclient.KeystoneTokenAuth{KeystoneToken: testToken},
					UserAgent:  appName + "/" + findModuleVersion(),
				}
				return &Client{
					authOpts: &AuthOpts{
						KeystoneToken: testToken,
					},
					baseClient:      baseClient,
					Users:           users.New(baseClient),
					ServiceUsers:    serviceusers.New(baseClient),
					Groups:          groups.New(baseClient),
					Roles:           roles.New(baseClient),
					Me:              me.New(baseClient),
					Projects:        projects.New(baseClient),
					S3Credentials:   s3credentials.New(baseClient),
					SAMLFederations: saml.New(baseClient),
					OIDCFederations: oidc.New(baseClient),
				}
			},
			expectedError: nil,
		},
		{
			name: "Test NewIAMClientV1 only with TokenAuth and APIUrl and HTTPClient",
			args: args{
				opts: []Option{
					WithAPIUrl(testURL),
					WithAuthOpts(&AuthOpts{
						KeystoneToken: testToken,
					}),
					WithCustomHTTPClient(&http.Client{
						Timeout: 10 * time.Second,
					}),
				},
			},
			expectedClient: func() *Client {
				baseClient := &baseclient.BaseClient{
					HTTPClient: &http.Client{
						Timeout: 10 * time.Second,
					},
					APIUrl:     testURL,
					AuthMethod: &baseclient.KeystoneTokenAuth{KeystoneToken: testToken},
					UserAgent:  appName + "/" + findModuleVersion(),
				}
				return &Client{
					authOpts: &AuthOpts{
						KeystoneToken: testToken,
					},
					baseClient:      baseClient,
					Users:           users.New(baseClient),
					ServiceUsers:    serviceusers.New(baseClient),
					Groups:          groups.New(baseClient),
					Roles:           roles.New(baseClient),
					Me:              me.New(baseClient),
					Projects:        projects.New(baseClient),
					S3Credentials:   s3credentials.New(baseClient),
					SAMLFederations: saml.New(baseClient),
					OIDCFederations: oidc.New(baseClient),
				}
			},
			expectedError: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert := assert.New(t)
			require := require.New(t)
			var expected *Client
			if tt.expectedClient != nil {
				expected = tt.expectedClient()
			}
			actual, err := New(tt.args.opts...)
			require.ErrorIs(err, tt.expectedError)

			if expected != nil {
				// Transport.Proxy is a func. Funcs can not be compared, so we use the same transport in both clients.
				expected.baseClient.HTTPClient.Transport = actual.baseClient.HTTPClient.Transport
			}
			assert.Equal(expected, actual)
		})
	}
}
