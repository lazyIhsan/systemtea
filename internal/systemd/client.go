// Package systemd talks to systemd over D-Bus to find and inspect
// Quadlet-generated units.
package systemd

import (
	"context"
	"fmt"
	"strings"

	dbus "github.com/coreos/go-systemd/v22/dbus"
)

// generatorPathMarker identifies unit files written by a systemd generator
// (which is how Podman Quadlet turns .container/.pod/.network files into
// .service units) rather than hand-authored unit files.
const generatorPathMarker = "/systemd/generator"

// Unit describes a single Quadlet-generated systemd unit.
type Unit struct {
	Name         string
	Description  string
	LoadState    string
	ActiveState  string
	SubState     string
	FragmentPath string
}

// Client wraps a systemd D-Bus connection.
type Client struct {
	conn *dbus.Conn
}

// New connects to the systemd manager over D-Bus.
func New(ctx context.Context) (*Client, error) {
	conn, err := dbus.NewSystemConnectionContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("connecting to systemd: %w", err)
	}
	return &Client{conn: conn}, nil
}

// Close closes the underlying D-Bus connection.
func (c *Client) Close() {
	c.conn.Close()
}

// ListQuadletUnits returns the systemd service units that were generated
// from Quadlet files (*.container, *.pod, *.network).
func (c *Client) ListQuadletUnits(ctx context.Context) ([]Unit, error) {
	statuses, err := c.conn.ListUnitsContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing units: %w", err)
	}

	var units []Unit
	for _, s := range statuses {
		if !strings.HasSuffix(s.Name, ".service") {
			continue
		}

		prop, err := c.conn.GetUnitPropertyContext(ctx, s.Name, "FragmentPath")
		if err != nil {
			continue
		}
		path, _ := prop.Value.Value().(string)
		if !strings.Contains(path, generatorPathMarker) {
			continue
		}

		units = append(units, Unit{
			Name:         s.Name,
			Description:  s.Description,
			LoadState:    s.LoadState,
			ActiveState:  s.ActiveState,
			SubState:     s.SubState,
			FragmentPath: path,
		})
	}

	return units, nil
}
