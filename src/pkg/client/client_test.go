package client

import (
	"net"
	"net/url"
	"testing"
)

func TestPath(t *testing.T) {
	point := "http://api.com/"
	endpoint := "/api/v1/file"
	port := "8000"
	expected := "http://api.com:8000/api/v1/file"

	u, err := url.Parse(point)
	if err != nil {
		t.Error(err)
	}

	if u.Hostname() != "api.com" {
		t.Fail()
	}
	u.Host = net.JoinHostPort(u.Hostname(), port)
	t.Logf("hostPort=%s", u.Host)
	u = u.JoinPath(endpoint)
	result := u.String()

	t.Logf("result=%s\n", result)
	if result != expected {
		t.Fail()
	}
}

const URL = `http://httpbin.org/`

func TestErrors(t *testing.T) {
	resp := NewHttpError(200, nil)
	t.Logf("StatusCode: %d\n", resp.StatusCode)
	t.Logf("Response: %s\n", string(resp.Body))
}
func TestApiClient(t *testing.T) {
	var client *ApiClient
	client = NewApiClient(URL)
	resp, err := client.Get("/get", nil)
	if err != nil {
		t.Error(err)
	}
	t.Logf("StatusCode: %d\n", resp.StatusCode)
	t.Logf("Response: %s\n", string(resp.Body))

	if resp.StatusCode != 200 {
		t.Fail()
	}

	resp, err = client.Get("/status/500", nil)
	if err == nil {
		t.Error("Must be error with 500 status code!")
	}
	if resp != nil {
		t.Error("Must be error with 500 status code!")
	}
	t.Logf("StatusCode: %d\n", err.StatusCode)
	t.Logf("Response: %s\n", string(err.Body))
}
