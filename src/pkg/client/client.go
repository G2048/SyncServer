package client

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
)

type HttpMethod = string
type Header = http.Header

// type Header = map[string]string

type ApiResponse struct {
	StatusCode int    `json:"status_code"`
	Body       []byte `json:"body,omitempty,omitzero"`
}

type ApiClient struct {
	Url    string
	Port   string
	client http.Client
}

func (api *ApiClient) SetPort(port string) *ApiClient {
	api.Port = port
	return api
}

func NewApiClient(url string) *ApiClient {
	return &ApiClient{
		Url:    url,
		Port:   "",
		client: http.Client{},
	}
}

func (api ApiClient) readBody(r *http.Response) ([]byte, error) {
	defer r.Body.Close()
	return io.ReadAll(r.Body)
}

func (api ApiClient) buildUrl(endpoint string) (*url.URL, error) {
	u, err := url.Parse(api.Url)
	if err != nil {
		return nil, err
	}

	u.Host = net.JoinHostPort(u.Hostname(), api.Port)
	u = u.JoinPath(endpoint)
	return u, nil
}

func (api *ApiClient) Request(method HttpMethod, endpoint string, headers Header, payload []byte) (*ApiResponse, *HttpError) {
	var err error
	var resp = &ApiResponse{}
	var req = &http.Request{Method: method, Header: headers}

	req.URL, err = api.buildUrl(endpoint)
	if err != nil {
		return nil, NewHttpError(420, []byte(err.Error()))
	}

	r, err := api.client.Do(req)
	if err != nil {
		panic(err)
		// return nil, err
	}
	resp.StatusCode = r.StatusCode
	resp.Body, err = api.readBody(r)
	if err != nil {
		slog.Error(err.Error())
		return nil, NewHttpError(420, []byte(err.Error()))
	}

	if r.StatusCode >= http.StatusInternalServerError {
		return nil, NewHttpError(r.StatusCode, nil)
	}
	if r.StatusCode >= http.StatusMultipleChoices {
		return nil, NewHttpError(r.StatusCode, resp.Body)
	}
	return resp, nil
}

func (api *ApiClient) Get(endpoint string, headers Header) (*ApiResponse, *HttpError) {
	return api.Request(http.MethodGet, endpoint, headers, nil)
}
func (api *ApiClient) Put(endpoint string, headers Header, payload []byte) (*ApiResponse, *HttpError) {
	return api.Request(http.MethodPut, endpoint, headers, payload)
}
func (api *ApiClient) Post(endpoint string, headers Header, payload []byte) (*ApiResponse, *HttpError) {
	return api.Request(http.MethodPost, endpoint, headers, payload)
}
func (api *ApiClient) Patch(endpoint string, headers Header, payload []byte) (*ApiResponse, *HttpError) {
	return api.Request(http.MethodPatch, endpoint, headers, payload)
}
