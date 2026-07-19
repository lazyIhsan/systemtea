// Package podman talks to the Podman REST API over its Unix socket to
// fetch container state for the containers backing Quadlet-generated
// systemd units.
package podman

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
)

// Container summarizes the Podman-reported state of a single container.
type Container struct {
	ID      string   `json:"Id"`
	Names   []string `json:"Names"`
	Image   string   `json:"Image"`
	State   string   `json:"State"`
	Status  string   `json:"Status"`
	Started int64    `json:"StartedAt"`
}

// Client talks to the Podman API over its Unix socket.
type Client struct {
	http *http.Client
}

// New returns a client that talks to the Podman API over the Unix socket
// at the given path (e.g. "/run/podman/podman.sock").
func New(socketPath string) *Client {
	return &Client{
		http: &http.Client{
			Transport: &http.Transport{
				DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
					var d net.Dialer
					return d.DialContext(ctx, "unix", socketPath)
				},
			},
		},
	}
}

// ListContainers returns all containers known to Podman, running or not.
func (c *Client) ListContainers(ctx context.Context) ([]Container, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"http://podman/v4.0.0/libpod/containers/json?all=true", nil)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("listing containers: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("listing containers: unexpected status %s", resp.Status)
	}

	var containers []Container
	if err := json.NewDecoder(resp.Body).Decode(&containers); err != nil {
		return nil, fmt.Errorf("decoding container list: %w", err)
	}
	return containers, nil
}
