package offcloud

import (
	"net/http"
	"net/url"

	"github.com/MunifTanjim/stremthru/core"
	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/MunifTanjim/stremthru/internal/request"
	"github.com/MunifTanjim/stremthru/store"
)

var DefaultHTTPClient = config.DefaultHTTPClient

type APIClientConfig struct {
	BaseURL    string // default: https://offcloud.com
	APIKey     string
	HTTPClient *http.Client
	UserAgent  string
}

type APIClient struct {
	BaseURL    *url.URL
	HTTPClient *http.Client
	apiKey     string
	agent      string

	reqQuery  func(query *url.Values, params request.Context)
	reqHeader func(query *http.Header, params request.Context)
}

func NewAPIClient(conf *APIClientConfig) *APIClient {
	if conf.UserAgent == "" {
		conf.UserAgent = "stremthru"
	}

	if conf.BaseURL == "" {
		conf.BaseURL = "https://offcloud.com"
	}

	if conf.HTTPClient == nil {
		conf.HTTPClient = DefaultHTTPClient
	}

	c := &APIClient{}

	baseUrl, err := url.Parse(conf.BaseURL)
	if err != nil {
		panic(err)
	}

	c.BaseURL = baseUrl
	c.HTTPClient = conf.HTTPClient
	c.apiKey = conf.APIKey
	c.agent = conf.UserAgent

	c.reqQuery = func(query *url.Values, params request.Context) {
	}

	c.reqHeader = func(header *http.Header, params request.Context) {
		header.Add("User-Agent", c.agent)
		header.Set("Authorization", "Bearer "+params.GetAPIKey(c.apiKey))
	}

	return c
}

type Ctx = request.Ctx

func (c APIClient) doRequest(req *http.Request, v ResponseEnvelop) (*http.Response, error) {
	res, err := c.HTTPClient.Do(req)
	err = processResponseBody(res, err, v)
	if err != nil {
		err := UpstreamErrorWithCause(err)
		err.InjectReq(req)
		// Offcloud can report an error in a 200 response.
		if res != nil && res.StatusCode >= http.StatusBadRequest {
			err.StatusCode = res.StatusCode
			if err.StatusCode == http.StatusTooManyRequests {
				err.Code = core.ErrorCodeTooManyRequests
				err.RetryAfter = res.Header.Get("Retry-After")
			}
		}
		if err.UpstreamCause != nil && err.StatusCode < http.StatusBadRequest {
			err.StatusCode = http.StatusBadRequest
		}
		return res, err
	}
	return res, nil

}

func (c APIClient) Request(method, path string, params request.Context, v ResponseEnvelop) (*http.Response, error) {
	if params == nil {
		params = &Ctx{}
	}
	req, err := params.NewRequest(c.BaseURL, method, path, c.reqHeader, c.reqQuery)
	if err != nil {
		error := core.NewStoreError("failed to create request")
		error.StoreName = string(store.StoreNameOffcloud)
		error.Cause = err
		return nil, error
	}
	return c.doRequest(req, v)
}
