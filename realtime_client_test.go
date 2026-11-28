package flagsmith

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
)

type countingTransport struct{ requests int }

func (t *countingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.requests++
	return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: req}, nil
}

func connectStream(client *Client, url string) error {
	return newRealtime(client, context.Background(), url, time.Time{}).connect()
}

func TestRealtimeUsesProxy(t *testing.T) {
	// Given
	var proxied []string
	proxy := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		proxied = append(proxied, req.URL.String())
	}))
	defer proxy.Close()
	client := NewClient("key", WithProxy(proxy.URL))

	// When
	err := connectStream(client, "http://realtime.invalid/stream")

	// Then
	assert.NoError(t, err)
	assert.Equal(t, []string{"http://realtime.invalid/stream"}, proxied)
}

func TestRealtimeUsesCustomClient(t *testing.T) {
	options := map[string]func(*countingTransport) Option{
		"WithHTTPClient": func(transport *countingTransport) Option {
			return WithHTTPClient(&http.Client{Transport: transport})
		},
		"WithRestyClient": func(transport *countingTransport) Option {
			return WithRestyClient(resty.New().SetTransport(transport))
		},
	}
	for name, option := range options {
		t.Run(name, func(t *testing.T) {
			// Given
			transport := &countingTransport{}
			client := NewClient("key", option(transport))

			// When
			err := connectStream(client, "http://realtime.invalid/stream")

			// Then
			assert.NoError(t, err)
			assert.Equal(t, 1, transport.requests)
		})
	}
}

func TestRealtimeStreamIgnoresRequestTimeout(t *testing.T) {
	// Given
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		rw.(http.Flusher).Flush()
		time.Sleep(200 * time.Millisecond)
	}))
	defer server.Close()
	client := NewClient("key", WithRequestTimeout(50*time.Millisecond))

	// When
	err := connectStream(client, server.URL)

	// Then
	assert.NoError(t, err)
}
