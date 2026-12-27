# Omaclip

A desktop clipboard manager for Omarchy that works on Linux and macOS. It tracks
your clipboard history, lets you browse and copy items, and is designed for a
keyboard-first workflow. Run it on multiple machines and they form a secure mesh,
automatically discovering each other and sharing their clipboards.

<https://github.com/user-attachments/assets/0fe02cc8-3e18-4d15-a089-144030f26b49>

It works on Linux and macOS, but it loves [Omarchy](https://omarchy.org),
hot-reloading its color scheme the moment your OS theme changes.

- In-memory clipboard history text and images (PNG/JPEG), up to 50 items
  (configurable)
- Keyboard navigation with shortcuts for quick copying (Ctrl+1..9)
- Expandable entries for viewing long text or larger image previews
- Image file copy support: copying an image file from a file manager
  (Finder, Nautilus, etc.) captures the actual image, not just the filename
- Live theme loading for Omarchy 3 and 4; colors update automatically when you
  switch themes
- Secure multi-machine sync, peers discover each other via mDNS and sync
  over HTTPS with certificate validation and a shared passphrase; only
  machines with the same passphrase can connect
- Checksum check first, before a sync from remote peer, no wasteful network traffic
- Optional mDNS interface binding for multi-NIC setups
- Manual peer configuration and fixed sync server port for VPN/routed networks

## Documentation

[Read the docs →](https://rhemvi.github.io/omaclip-docs/)

Everything you need to get started with Omaclip.

## Installation

### Option 1 — AUR (recommended for Arch / Omarchy)

```bash
yay -S omaclip-bin
```

### Option 2 — One-liner

The install script detects your OS, architecture, and package manager,
installs the required dependencies, and places the binary in `/usr/local/bin`.

```sh
curl -fsSL https://raw.githubusercontent.com/rhemvi/omaclip/master/install.sh | sh
```

### Option 3 — Manual installation

#### Linux

Install the runtime dependencies for your distro, then download and install
the binary.

##### Debian / Ubuntu

```bash
sudo apt install libgtk-4-1 libwebkitgtk-6.0-4 xclip
curl -fsSL https://github.com/rhemvi/omaclip/releases/latest/download/omaclip-linux-amd64 -o omaclip
sudo install -m 755 omaclip /usr/local/bin/omaclip
```

##### Arch Linux

```bash
sudo pacman -S --needed gtk4 webkitgtk-6.0 wl-clipboard
curl -fsSL https://github.com/rhemvi/omaclip/releases/latest/download/omaclip-linux-amd64 -o omaclip
sudo install -m 755 omaclip /usr/local/bin/omaclip
```

##### Fedora / RHEL

```bash
sudo dnf install gtk4 webkitgtk6.0 wl-clipboard
curl -fsSL https://github.com/rhemvi/omaclip/releases/latest/download/omaclip-linux-amd64 -o omaclip
sudo install -m 755 omaclip /usr/local/bin/omaclip
```

##### openSUSE

```bash
sudo zypper install libgtk-4-1 libwebkitgtk-6_0-4 xclip
curl -fsSL https://github.com/rhemvi/omaclip/releases/latest/download/omaclip-linux-amd64 -o omaclip
sudo install -m 755 omaclip /usr/local/bin/omaclip
```

> For ARM64 machines replace `omaclip-linux-amd64` with
> `omaclip-linux-arm64`.

#### macOS

Requires macOS 13 Ventura or later.

No extra dependencies needed, macOS already ships with WebKit.

```bash
# Intel
curl -fsSL https://github.com/rhemvi/omaclip/releases/latest/download/omaclip-darwin-amd64 -o omaclip
sudo install -m 755 omaclip /usr/local/bin/omaclip

# Apple Silicon (M1/M2/M3)
curl -fsSL https://github.com/rhemvi/omaclip/releases/latest/download/omaclip-darwin-arm64 -o omaclip
sudo install -m 755 omaclip /usr/local/bin/omaclip
```

## Omarchy launcher icon

To make the launcher icon follow your Omarchy theme, run this once as your
regular user after installing Omaclip (including via the AUR):

```bash
omaclip --setup-themed-icon-omarchy
```

The command asks before installing the bundled template at
`~/.config/omarchy/icons/papercraft/omaclip.svg.tpl`. Press Enter to cancel.
It preserves existing icons and exits without launching the app.

## Omarchy shell plugin

Omarchy users can install the [Omarchy Omaclip QML plugin](https://github.com/rhemvi/omarchy-omaclip)
to start Omaclip automatically in a Hyprland special workspace and register a
copy hook that closes the workspace and pastes the copied entry into the focused
window at the cursor location.

## Configuration

Omaclip can be configured via CLI flags or environment variables. Run
`omaclip --help` to see all options.

### Single instance and window controls

Omaclip runs once per desktop session, with or without the tray. Running
`omaclip` again brings the existing window to the front, restoring it if
minimized. The original process keeps its configuration, history, pins and
peer connections. To change startup settings, quit Omaclip and start it again.

```bash
omaclip --show
omaclip --hide
omaclip --toggle
```

| Command | Environment variable | Not running | Visible | Hidden or minimized |
| --- | --- | --- | --- | --- |
| `omaclip` | — | Normal startup | Focus | Show or restore and focus |
| `omaclip --show` | `OMACLIP_SHOW` | Start visible | Focus | Show or restore and focus |
| `omaclip --hide` | `OMACLIP_HIDE` | Exit successfully | Hide | Stay hidden or hide the minimized window |
| `omaclip --toggle` | `OMACLIP_TOGGLE` | Start visible | Hide | Show or restore and focus |

All three flags default to false. Enable at most one, including via environment
variables. On first launch, `--show` and `--toggle` override `--tray-start-hidden`.
Hiding keeps Omaclip running even without a tray. Run `omaclip` to bring it back.

For example, bind Super+V in Hyprland by adding this to your configuration:

```ini
bind = SUPER, V, exec, omaclip --toggle
```

On Linux, Wails uses the D-Bus session bus for single-instance enforcement
and window commands. Launches must share the same session bus. If the bus
is unavailable, Wails logs a warning and runs without single-instance support.
A new launch can then start a separate process, and `--hide` simply exits.

### Passphrase

On first launch, omaclip will prompt for a passphrase used to secure peer
sync. It is saved by default to `~/.config/omaclip/config.json`. All machines must
share the same passphrase to discover and sync with each other.

### Copy hook

`--copy-hook` runs a shell command after Omaclip successfully writes a selected
local or remote entry to the system clipboard.

To verify the hook is running, show a desktop notification after copying an
entry:

```bash
omaclip --copy-hook='notify-send "Omaclip" "Copy hook triggered"'
```

For example, if Omaclip is open on a Hyprland special workspace named
`scratchpad`, this closes the workspace, restores focus to the previous
window, and pastes the selected entry with `wtype`:

```bash
omaclip --copy-hook='hyprctl dispatch "hl.dsp.workspace.toggle_special(\"scratchpad\")" && sleep 0.2 && wtype -M ctrl -M shift -P v -p v -m shift -m ctrl'
```

### mDNS interface binding

By default, mDNS peer discovery uses IPv4 multicast on all eligible network
interfaces. On machines with multiple NICs (e.g. WiFi + Ethernet), it is
recommended to set `--peers-mdns-interface` so both mDNS advertising and
browsing use the intended local network interface.

This is useful for local mDNS networks. VPNs such as Tailscale generally do not
carry mDNS multicast between machines, so use manual peers for those setups.

```bash
# CLI flag
omaclip --peers-mdns-interface en0

# Environment variable
export OMACLIP_PEERS_MDNS_INTERFACE=en0
```

Common interface names: `en0` (macOS WiFi), `wlan0` (Linux WiFi),
`eth0` (Linux Ethernet).

To make it permanent, add the export to your shell profile (`~/.zshrc`,
`~/.bashrc`, etc.).

### Manual peers and fixed sync port

By default, omaclip uses mDNS to discover peers on the local network and starts
its sync HTTPS server on a random OS-assigned port. For VPN or routed networks
such as Tailscale, mDNS may not cross network boundaries and the random port can
change after restart. In that setup, run each machine with a fixed sync server
port and manually list the other peers by Tailscale IPv4 address:

```bash
# On this machine, listen on a stable port and pull from davel over Tailscale
omaclip --sync-server-port=36742 \
  --peers-list=davel@100.101.102.103:36742
```

Use the same passphrase on every machine. The `name@` prefix is optional and is
only used as the display name; the address must be an IP and port. To specify
multiple peers, separate them with semicolons and quote the value in your shell:
`--peers-list='davel@100.101.102.103:36742;alice@100.104.105.106:36742'`.
When `--peers-list` is set, mDNS discovery is skipped entirely.

Environment variable equivalent:

```bash
export OMACLIP_SYNC_SERVER_PORT=36742
export OMACLIP_PEERS_LIST=davel@100.101.102.103:36742
```

Run this on every machine that should participate in the mesh. Each machine
should use its own fixed `--sync-server-port` and list the other machines with
their respective Tailscale IPs in `--peers-list`; once both sides point at each
other, their clipboards sync between them.

For example, on `alice`:

```bash
omaclip --sync-server-port=36742 \
  --peers-list=davel@100.101.102.103:36742
```

And on `davel`:

```bash
omaclip --sync-server-port=36742 \
  --peers-list=alice@100.104.105.106:36742
```

### System tray

The tray is off by default. Run `omaclip --tray-enable` to keep Omaclip running
when you close the window. Add `--tray-start-hidden` to start in the tray.
If no tray host is available, Omaclip opens normally and closing the window
quits the app.
Choose **Quit Omaclip** from the tray menu to exit.

The tray icon updates live to match the foreground color of your Omarchy theme.
No restart or launcher icon setup is required.

## Firewall configuration

If a firewall is enabled, allow mDNS discovery and Omaclip's HTTPS sync traffic
on the trusted local network. Using a fixed sync port makes the firewall rules
predictable:

```bash
omaclip --peers-mdns-interface=wlan0 --sync-server-port=36742
```

For example, with UFW:

```bash
# Receive mDNS queries
sudo ufw allow in on wlan0 proto udp \
  from 192.168.1.0/24 to 224.0.0.251 port 5353 \
  comment 'allow-omaclip-mdns-queries'

# Receive mDNS responses on the ephemeral ports used by hashicorp/mdns
sudo ufw allow in on wlan0 proto udp \
  from 192.168.1.0/24 port 5353 to any port 32768:60999 \
  comment 'allow-omaclip-mdns-responses'

# Receive clipboard synchronization requests
sudo ufw allow in on wlan0 proto tcp \
  from 192.168.1.0/24 to any port 36742 \
  comment 'allow-omaclip-sync'
```

Replace the interface, subnet, sync port, and ephemeral port range as needed.
On Linux, check the current ephemeral port range with
`sysctl net.ipv4.ip_local_port_range`. Keep these rules restricted to your
trusted LAN.

## Live Development

Builds use Go 1.27.5.

On Linux, Wails uses GTK 4 and WebKitGTK 6.0 by default. On Debian or Ubuntu, run
`sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`.
On Arch Linux, install `base-devel`, `gtk4`, and `webkitgtk-6.0`.
Run `go test ./...` to test without any toolkit-specific build tags.

Run `task app:dev` in the project directory to install the pinned Wails CLI and start development mode.
This will run a Vite development server that will provide very fast hot reload
of your frontend changes on Wails' managed development port (9245 by default).

## Building

To build a redistributable, production ready package, run:

```bash
task app:build
./build/bin/omaclip
```

## Known Limitations

### Clipboard monitoring on GNOME/Mutter (Wayland)

On desktops that use GNOME's Mutter compositor (Fedora, Ubuntu, Pop!_OS, etc.),
clipboard monitoring may cause brief focus flicker. This is a Wayland security
restriction: the standard clipboard protocol only delivers content to the
focused window, so `wl-paste` must briefly acquire focus on each poll cycle.

Compositors built on wlroots (Hyprland, Sway, etc.) are not affected because
they support the `wlr-data-control` protocol, which allows background clipboard
access without focus changes. On these compositors, omaclip uses event-driven
watching with `wl-paste --watch` and no polling is needed.

X11 sessions and macOS are also unaffected.
