package client

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/selectel/iam-go/iamerrors"
	"github.com/selectel/iam-go/internal/client/testdata"
)

//nolint:funlen // This is a test function.
func TestDoRequest(t *testing.T) {
	type args struct {
		body   io.Reader
		method string
		url    string
	}
	tests := []struct {
		name          string
		args          args
		prepare       func()
		expectedBody  []byte
		expectedError error
	}{
		{
			name: "Test DoRequest GET method",
			args: args{
				method: http.MethodGet,
				url:    testdata.TestURL,
				body:   nil,
			},
			prepare: func() {
				httpmock.RegisterResponder(http.MethodGet, testdata.TestURL,
					func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(200, testdata.TestDoRequestRaw)
						return resp, nil
					})
			},
			expectedBody:  []byte(testdata.TestDoRequestRaw),
			expectedError: nil,
		},
		{
			name: "Test DoRequest POST method",
			args: args{
				method: http.MethodPost,
				url:    testdata.TestURL,
				body:   bytes.NewReader([]byte(testdata.TestDoRequestRaw)),
			},
			prepare: func() {
				httpmock.RegisterResponder(http.MethodPost, testdata.TestURL,
					func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(200, testdata.TestDoRequestRaw)
						return resp, nil
					})
			},
			expectedBody:  []byte(testdata.TestDoRequestRaw),
			expectedError: nil,
		},
		{
			name: "Test DoRequest GET method return Error",
			args: args{
				method: http.MethodGet,
				url:    testdata.TestURL,
				body:   nil,
			},
			prepare: func() {
				httpmock.RegisterResponder(http.MethodGet, testdata.TestURL,
					func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(403, testdata.TestDoRequestErr)
						return resp, nil
					})
			},
			expectedBody:  nil,
			expectedError: iamerrors.ErrForbidden,
		},
		{
			name: "Test DoRequest GET 404 with empty body",
			args: args{
				method: http.MethodGet,
				url:    testdata.TestURL,
				body:   nil,
			},
			prepare: func() {
				httpmock.RegisterResponder(http.MethodGet, testdata.TestURL,
					func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(404, "")
						return resp, nil
					})
			},
			expectedBody:  nil,
			expectedError: iamerrors.ErrNotFound,
		},
		{
			name: "Test DoRequest GET 404 with whitespace body",
			args: args{
				method: http.MethodGet,
				url:    testdata.TestURL,
				body:   nil,
			},
			prepare: func() {
				httpmock.RegisterResponder(http.MethodGet, testdata.TestURL,
					func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(404, " \n")
						return resp, nil
					})
			},
			expectedBody:  nil,
			expectedError: iamerrors.ErrNotFound,
		},
		{
			name: "Test DoRequest GET 500 with empty body",
			args: args{
				method: http.MethodGet,
				url:    testdata.TestURL,
				body:   nil,
			},
			prepare: func() {
				httpmock.RegisterResponder(http.MethodGet, testdata.TestURL,
					func(r *http.Request) (*http.Response, error) {
						resp := httpmock.NewStringResponse(500, "")
						return resp, nil
					})
			},
			expectedBody:  nil,
			expectedError: iamerrors.ErrInternalAppError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert := assert.New(t)
			require := require.New(t)

			baseClient := &BaseClient{
				HTTPClient: &http.Client{},
				APIUrl:     tt.args.url,
				AuthMethod: &KeystoneTokenAuth{KeystoneToken: testdata.TestToken},
				UserAgent:  testdata.TestUserAgent,
			}

			httpmock.ActivateNonDefault(baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()

			tt.prepare()

			ctx := context.Background()
			actualBody, err := baseClient.DoRequest(ctx, DoRequestInput{
				Body:   tt.args.body,
				Method: tt.args.method,
				Path:   "/",
			})

			require.ErrorIs(err, tt.expectedError)
			assert.Equal(tt.expectedBody, actualBody)
		})
	}
}

func TestDoRequestQuery(t *testing.T) {
	tests := []struct {
		name            string
		apiURL          string
		path            string
		query           url.Values
		expectedRawQ    string
		expectedURLPath string
	}{
		{
			name:            "Test DoRequest without query",
			path:            "/",
			query:           nil,
			expectedRawQ:    "",
			expectedURLPath: "/",
		},
		{
			name:            "Test DoRequest with query is encoded",
			path:            "/",
			query:           url.Values{"project_id": {"p 1&x"}, "user_id": {"u1"}},
			expectedRawQ:    "project_id=p+1%26x&user_id=u1",
			expectedURLPath: "/",
		},
		{
			name:            "Test DoRequest with path and query keeps path clean",
			path:            "iam/v1/users/credentials",
			query:           url.Values{"project_id": {"p1"}},
			expectedRawQ:    "project_id=p1",
			expectedURLPath: "/iam/v1/users/credentials",
		},
		{
			name:            "Test DoRequest merges query with the one of APIUrl",
			apiURL:          testdata.TestURL + "?region=ru-1&project_id=base",
			path:            "iam/v1/users",
			query:           url.Values{"project_id": {"p1"}},
			expectedRawQ:    "project_id=p1&region=ru-1",
			expectedURLPath: "/iam/v1/users",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert := assert.New(t)
			require := require.New(t)

			apiURL := tt.apiURL
			if apiURL == "" {
				apiURL = testdata.TestURL
			}

			baseClient := &BaseClient{
				HTTPClient: &http.Client{},
				APIUrl:     apiURL,
				AuthMethod: &KeystoneTokenAuth{KeystoneToken: testdata.TestToken},
				UserAgent:  testdata.TestUserAgent,
			}

			httpmock.ActivateNonDefault(baseClient.HTTPClient)
			defer httpmock.DeactivateAndReset()

			var actualRawQuery, actualPath string
			httpmock.RegisterResponder(http.MethodGet, `=~^http://example\.org/`,
				func(r *http.Request) (*http.Response, error) {
					actualRawQuery = r.URL.RawQuery
					actualPath = r.URL.Path
					return httpmock.NewStringResponse(200, testdata.TestDoRequestRaw), nil
				})

			_, err := baseClient.DoRequest(context.Background(), DoRequestInput{
				Method: http.MethodGet,
				Path:   tt.path,
				Query:  tt.query,
			})

			require.NoError(err)
			assert.Equal(tt.expectedRawQ, actualRawQuery)
			assert.Equal(tt.expectedURLPath, actualPath)
		})
	}
}
