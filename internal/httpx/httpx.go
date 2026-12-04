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

func (c *Client) Fetch(host string) string {
	for _, scheme := range []string{"https://", "http://"} {
		if body, ok := c.get(scheme + host); ok {
			return body
		}
	}
	return ""
}

func (c *Client) get(target string) (string, bool) {
	request, err := http.NewRequest("GET", target, nil)
	if err != nil {
		return "", false
	}
	request.Header.Set("User-Agent", c.options.Agent)
	response, err := c.http.Do(request)
	if err != nil {
		return "", false
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, 2<<20))
	if err != nil {
		return "", false
	}
	return string(data), true
}
