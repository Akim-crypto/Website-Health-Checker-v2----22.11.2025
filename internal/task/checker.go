package task

import (
	"context"
	"net"
	"net/http"
	"strings"
	"time"
)

type Checker interface {
	Check(ctx context.Context, rawURL string) LinkStatus
}

type HTTPChecker struct {
	client *http.Client
}

func NewHTTPChecker(timeout time.Duration) *HTTPChecker {
	transport := &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		DialContext: (&net.Dialer{
			Timeout:   timeout,
			KeepAlive: 30 * time.Second,
		}).DialContext,
	}

	return &HTTPChecker{
		client: &http.Client{
			Timeout:   timeout,
			Transport: transport,
		},
	}
}

func (c *HTTPChecker) Check(ctx context.Context, rawURL string) LinkStatus {
	if rawURL == "" {
		return StatusNotAvail
	}

	url := rawURL
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "https://" + url
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return StatusNotAvail
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return StatusNotAvail
	}
	resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return StatusAvailable
	}
	return StatusNotAvail
}
