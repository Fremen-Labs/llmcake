package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"
)

// HealthOK is true only for HTTP 200 and a JSON body with ok == true.
// Trailing whitespace, including the newline from jsonx.Encode, is accepted.
func HealthOK(status int, body []byte) bool {
	if status != http.StatusOK {
		return false
	}
	var probe struct {
		OK bool `json:"ok"`
	}
	if err := json.Unmarshal(body, &probe); err != nil {
		return false
	}
	return probe.OK
}

// Check dials the health URL for bind and reads at most 1024 bytes.
func Check(ctx context.Context, bind string) error {
	host, port, err := ParseBind(bind)
	if err != nil {
		return err
	}
	addr, err := DialAddr(host, port)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	u := &url.URL{Scheme: "http", Host: addr, Path: "/v1/health"}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return fmt.Errorf("health: %w", err)
	}
	dialer := &net.Dialer{Timeout: time.Second}
	client := &http.Client{
		Timeout: time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Transport: &http.Transport{
			Proxy:             func(*http.Request) (*url.URL, error) { return nil, nil },
			DisableKeepAlives: true,
			DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
				return dialer.DialContext(ctx, network, addr)
			},
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("health: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024))
	if err != nil {
		return fmt.Errorf("health: read: %w", err)
	}
	if !HealthOK(resp.StatusCode, body) {
		return errors.New("health: not ok")
	}
	return nil
}
