package control

import (
	"encoding/json"
	"fmt"
	"net"
	"time"
)

// Client talks to a running daemon over its control socket.
type Client struct {
	Path    string
	Timeout time.Duration
}

// NewClient returns a client using the default query timeout.
func NewClient(path string) *Client {
	return &Client{Path: path, Timeout: 3 * time.Second}
}

// Do sends one request and decodes the response.
func (c *Client) Do(req Request) (*Response, error) {
	path := c.Path
	if path == "" {
		path = DefaultSocketPath
	}
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	conn, err := net.DialTimeout("unix", path, timeout)
	if err != nil {
		return nil, fmt.Errorf("control: connect %s: %w (is `tun-cake -run` active?)", path, err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))

	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return nil, fmt.Errorf("control: send request: %w", err)
	}
	var resp Response
	if err := json.NewDecoder(conn).Decode(&resp); err != nil {
		return nil, fmt.Errorf("control: read response: %w", err)
	}
	if !resp.OK {
		if resp.Error == "" {
			resp.Error = "request failed"
		}
		return nil, fmt.Errorf("control: %s", resp.Error)
	}
	return &resp, nil
}

// Status fetches the aggregate status view.
func (c *Client) Status() (*Status, error) {
	resp, err := c.Do(Request{Op: "status"})
	if err != nil {
		return nil, err
	}
	if resp.Status == nil {
		return nil, fmt.Errorf("control: status response missing payload")
	}
	return resp.Status, nil
}

// Flows fetches the connection table with the given filter.
func (c *Client) Flows(filter FlowFilter, sortKey string, limit int) (*FlowResult, error) {
	resp, err := c.Do(Request{Op: "flows", Filter: filter, Sort: sortKey, Limit: limit})
	if err != nil {
		return nil, err
	}
	if resp.Flows == nil {
		return nil, fmt.Errorf("control: flows response missing payload")
	}
	return resp.Flows, nil
}
