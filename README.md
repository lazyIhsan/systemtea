# systemtea

A terminal UI for Podman Quadlets, built with [Bubble Tea](https://github.com/charmbracelet/bubbletea).

Quadlets describe containers as systemd units, but debugging one means
jumping between `systemctl status`, `journalctl`, and `podman ps` —
three tools, three mental models. systemtea correlates all of it in one
view: which unit is failed, which container it generated, and why it died.

## Status

Early development. Not yet usable.

## What it does

- Lists Quadlet-generated units (`*.container`, `*.pod`, `*.network`)
  alongside their live systemd state (active / failed / restarting)
- Cross-references each unit with its running container's stats
  (CPU, memory, uptime) via the Podman API
- Streams container logs live, scoped to the selected unit
- Start / stop / restart a unit directly from the TUI
- Filter/search across units

## Why not just use lazydocker?

lazydocker talks to the Docker/Podman API only — it has no concept of
the systemd unit wrapping the container. If a Quadlet fails to start,
lazydocker won't tell you why; `systemctl status` will, but won't show
you the container. systemtea sits at the intersection.

## Stack

- Go
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [go-systemd](https://github.com/coreos/go-systemd) — systemd D-Bus bindings
- Podman REST API over its Unix socket (via stdlib `net/http`) — container stats/logs

## Installation

Coming once there's something worth installing.

## License

Apache-2.0
