package httpx

import (
	"crypto/tls"
	"io"
	"net/http"
	"net/url"
	"time"
)

type Options struct {
	Timeout  time.Duration
	Insecure bool
	Proxy    string
	Agent    string
}

type Client struct {
	http    *http.Client
	options Options
}

func New(options Options) *Client {
	transport := &http.Transport{
		TLSClientConfig:     &tls.Config{InsecureSkipVerify: options.Insecure},
		MaxIdleConnsPerHost: 32,
		ForceAttemptHTTP2:   true,
	}
	if options.Proxy != "" {
		if parsed, err := url.Parse(options.Proxy); err == nil {
			transport.Proxy = http.ProxyURL(parsed)
		}
	}
	return &Client{
		http: &http.Client{
			Transport: transport,
			Timeout:   options.Timeout,
		},
		options: options,
	}
}

type Response struct {
	Status int
	Header http.Header
	Body   string
}

func (c *Client) Fetch(host string) (Response, bool) {
	for _, scheme := range []string{"https://", "http://"} {
		if response, ok := c.get(scheme + host); ok {
			return response, true
		}
	}
	return Response{}, false
}

func (c *Client) get(target string) (Response, bool) {
	request, err := http.NewRequest("GET", target, nil)
	if err != nil {
		return Response{}, false
	}
	request.Header.Set("User-Agent", c.options.Agent)
	response, err := c.http.Do(request)
	if err != nil {
		return Response{}, false
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, 2<<20))
	if err != nil {
		return Response{}, false
	}
	return Response{Status: response.StatusCode, Header: response.Header, Body: string(data)}, true
}
