# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.12.0] - 2026-12-27

### Added

- Added a link to the [Omaclip documentation](https://rhemvi.github.io/omaclip-docs/) in the README.

### Changed

- Linux builds now require GTK 4 and WebKitGTK 6.0 instead of GTK 3 and WebKit2GTK 4.1. The installer and `omaclip-bin` AUR package install the new dependencies automatically.
- On Arch Linux and Omarchy, manual installations require `gtk4` and `webkitgtk-6.0`.

### Fixed

- The installer now works with POSIX `sh` on systems where `/bin/sh` is not Bash.
- The AUR package now uses versioned icon and license filenames so upgrades do not reuse stale cached files.

## [0.11.0] - 2026-12-25

### Added

- Enable the system tray with `--tray-enable` to keep Omaclip running when you close the window. Add `--tray-start-hidden` to start in the tray. Use the tray menu to show, hide, or quit Omaclip.
- On Omarchy, the tray icon updates live to match the theme's foreground color. No launcher icon setup is required.

### Changed

- Redesigned the app icon as a clipboard with a paste key. Run `omaclip --setup-themed-icon-omarchy` to enable theme colors with Omarchy's Papercraft icon set.
- Set the minimum macOS version to 13.0 (Ventura) to match Go 1.27.
- Updated the macOS ARM64 release build to use GitHub's `macos-latest` runner instead of the retired macOS 14 image.
- Migrated the desktop application, generated bindings, events, and build tooling from Wails v2 to Wails v3.2.0.
- Kept GTK 3 and WebKit2GTK 4.1 for Linux builds and packages.
- Updated Go dependencies and upgraded Vue to 3.5.48, Pinia to 4.1.1, Vite to 8.4.6, and Tailwind CSS to 4.3.5.
- Switched builds to Go 1.27.5 and golangci-lint v2.16.0.

### Fixed

- Fixed duplicate startup errors when the configured mDNS interface is unavailable.

## [0.10.0] - 2026-09-08

### Changed

- Replaced repeated clipboard payload downloads with protocol v2: precomputed history checksums, payload-free manifests, and SHA-256-verified downloads of only missing text/image content.
- Remote histories update atomically after all content arrives; failed downloads preserve the previous complete history and reuse successfully fetched content on subsequent polls.
- Require protocol v2 on every peer, with incompatible mDNS advertisements excluded and no legacy fallback.
- Simplified the README copy-hook documentation by removing redundant implementation details and the duplicate environment-variable example.
- Replaced the bundled Hyprland scratchpad setup with a link to the dedicated Omarchy Omaclip QML plugin.

## [0.9.0] - 2026-08-18

### Added

- Configurable post-copy shell hook via `OMACLIP_COPY_HOOK` / `--copy-hook`, triggered after a selected local or remote entry is written to the system clipboard.

### Fixed

- Aligned the built-in Tokyo Night `color0` with Omarchy 4's `lighter_background` so elevated surfaces remain distinct when no Omarchy theme is available.

## [0.8.1] - 2026-08-13

### Changed

- Mapped Omarchy 4 `color0` to `lighter_background` so elevated UI surfaces remain distinct from the main background.

## [0.8.0] - 2026-08-13

### Changed

- Added theme loading for Omarchy 3 and 4, including automatic path discovery, semantic Omarchy 4 colors, and explicit path overrides.
- Expanded README networking configuration docs with mDNS interface binding recommendations and manual peer examples for Tailscale/VPN mesh sync.
- Replaced `grandcat/zeroconf` with the actively maintained `hashicorp/mdns` package to improve long-term maintainability and mDNS stability; registration and discovery now run per eligible IPv4 interface and aggregate each browse cycle before expiring peers.
- Updated Vue, Pinia, Vite, Tailwind CSS, and their frontend integrations to the latest releases; the updated dependency graph has no known npm vulnerabilities.

## [0.7.0] - 2026-08-11

### Added

- Configurable sync HTTPS server port via `OMACLIP_SYNC_SERVER_PORT` / `--sync-server-port`; the server always listens on all IPv4 interfaces and defaults to an OS-assigned port

### Changed

- Upgraded the Wails framework and CLI from v2.12.0 to v2.14.0 across application dependencies, local tasks, and CI/release workflows
- Updated direct and transitive Go dependencies to their latest compatible versions
- Upgraded golangci-lint from v2.11.4 to v2.12.2 and pinned local lint tasks to the same version as CI
- mDNS advertisement now filters out loopback, unspecified, multicast, link-local, non-global-unicast, IPv6, and Docker bridge-range addresses
- Moved repository agent instructions to the tool-neutral `AGENTS.md` convention

## [0.6.1] - 2026-04-17

### Fixed

- Pin icon is no longer shown on remote clipboard items (pinning is local-only)
- Pinned items now display a 2px accent-coloured left border for clear visual distinction

## [0.6.0] - 2026-04-17

### Added

- Pin clipboard items to the top of the local history; pinned entries are preserved when history exceeds its cap. Configurable via `OMACLIP_CLIPBOARD_MAX_PINNED` (default 3); exceeding the cap auto-unpins the oldest pin (FIFO). Press `p` to toggle pin on the selected item.

## [0.5.0] - 2026-04-14

### Added

- Manual peers via `OMACLIP_PEERS_LIST` / `--peers-list` flag: specify peers as `[name@]ip:port` (e.g. `dell@192.168.1.53:36742` or `192.168.1.53:36742`); when set, mDNS discovery is skipped entirely. The `name@` prefix is optional — if omitted, the peer is displayed as `ip:port` in the UI.

## [0.4.1] - 2026-04-13

### Fixed

- macOS clipboard watcher used invalid AppleScript to read pasteboard change count, causing it to fail and fall back to polling
- Repeated "image-rejected" entries no longer spam clipboard history when an oversized image stays on the clipboard
- macOS: large clipboard images (screenshots) no longer cause timeouts; replaced generic `clipboard info` with targeted per-type queries to avoid pasteboard serialization

## [0.4.0] - 2026-04-12

### Added

- macOS clipboard watcher that polls the pasteboard change count, avoiding expensive clipboard reads when nothing has changed
- `io.LimitReader` protection on all pipe-based clipboard reads (`wl-paste`, `xclip`, `xsel`, `pbpaste`) to prevent unbounded memory usage

### Changed

- Oversized images are now rejected before loading into memory; backends check file/pipe size early instead of reading the full payload first

### Fixed

- macOS image read errors are now propagated and logged instead of being silently dropped

## [0.3.5] - 2026-04-11

### Fixed

- All backends: copying a file in a file manager no longer leaks the file path/URI into clipboard history
- Clipboard type detection now correctly matches `text/plain;charset=utf-8` as a text type

## [0.3.4] - 2026-04-11

### Fixed

- macOS: prefer PNG over JPEG when reading images from the clipboard, preventing duplicate history entries when copying an image back from history
- macOS: copying a non-image file (e.g. PDF) no longer adds the file's icon to clipboard history

## [0.3.3] - 2026-04-11

### Added

- Wayland and xclip backends now read the best available image format from the clipboard (preferring PNG, then JPEG, BMP, TIFF, WEBP) instead of only requesting `image/png`

### Fixed

- Image file detection (`isImageFile`) is now case-insensitive so files with uppercase extensions (`.PNG`, `.JPG`, `.HEIC`) are correctly recognised
- All clipboard backend exec calls now use `context.WithTimeout` (2s) to prevent the polling loop from hanging indefinitely if a clipboard binary stalls

## [0.3.2] - 2026-04-11

### Added

- WebP, BMP, and TIFF image decoding support via `golang.org/x/image`; these formats are now correctly converted to PNG on copy-out
- Rejected image entries are now highlighted on keyboard navigation and mouse hover, matching the selection style of regular entries

### Fixed

- Copy-out now falls back to the original MIME type when PNG conversion is not supported (e.g. AVIF, HEIC) instead of incorrectly labelling the data as `image/png`
- `toPNG` now logs a warning when image format decoding fails instead of silently returning unconverted data

## [0.3.1] - 2026-04-10

### Fixed

- Remote sync endpoint now returns up to `MaxHistory` valid entries even when rejected image entries are present in history; previously rejected entries consumed slots in the limit, causing fewer entries to be returned to peers

## [0.3.0] - 2026-04-10

### Changed

- Images are now stored in their original format (JPEG, PNG, etc.) instead of being normalised to PNG on ingestion, significantly reducing memory usage and eliminating the ~7s conversion delay for large images
- On copy-out, non-PNG images are converted to PNG for clipboard compatibility using fast compression (`png.BestSpeed`); PNG images are returned as-is with no conversion
- Replaced single `OMACLIP_CLIPBOARD_MAX_IMAGE_MB` with two separate limits:
  - `OMACLIP_CLIPBOARD_MAX_PNG_IMAGE_MB` (default 5) for PNG images from the compositor (screenshots, browser copies)
  - `OMACLIP_CLIPBOARD_MAX_NON_PNG_IMAGE_MB` (default 2) for compressed formats like JPEG from file managers or macOS clipboard

### Added

- Rejected images now appear as warning entries in the clipboard history so the user knows why an image was not stored
- Rejected image entries are not copyable (keyboard shortcuts skip them) and are excluded from remote sync

### Fixed

- Sync endpoint now serves the actual image MIME type instead of hardcoding `image/png`
- Peer fetcher now populates `ImageMimeType` from the HTTP response `Content-Type` header
- Re-copying an image from omaclip no longer triggers a spurious "exceeds size limit" warning

## [0.2.1] - 2026-04-10

### Changed

- Refactored clipboard type parsing to use `strings.SplitSeq` iterator instead of `strings.Split`, avoiding intermediate slice allocation
- Max image size extracted from a hardcoded constant to the configuration struct, making it configurable via `OMACLIP_CLIPBOARD_MAX_IMAGE_MB` (default lowered from 25 MB to 5 MB)
- Log a warning when an image is rejected for exceeding the size limit
- Updated Go dependencies to latest versions

## [0.2.0] - 2026-04-10

### Added

- `--peers-mdns-interface` flag to bind mDNS to a specific network interface, useful for multi-homed hosts (contributed by [@K53N0](https://github.com/K53N0))
- Broader image type support: clipboard now detects images copied from file managers (PNG, JPEG, GIF, BMP, WebP, TIFF) in addition to raw PNG (contributed by [@K53N0](https://github.com/K53N0))
- mDNS registration now logs the advertised IPs for easier network debugging (contributed by [@ntavelis](https://github.com/ntavelis))

### Changed

- Replaced `hashicorp/mdns` with `grandcat/zeroconf` for more reliable peer discovery (contributed by [@K53N0](https://github.com/K53N0))
- Refactored `startNetworking` error handling: the function now returns an error instead of calling `os.Exit` directly, keeping exit logic centralised in the startup function (contributed by [@ntavelis](https://github.com/ntavelis))
- Simplified mDNS browse logic: IPv6 fallback removed (IPv4-only traffic enforced); peers with no IPv4 address are skipped rather than stored with an empty address (contributed by [@ntavelis](https://github.com/ntavelis))
- Updated Go dependencies to latest versions (contributed by [@ntavelis](https://github.com/ntavelis))
- macOS clipboard backend consolidated: dropped the text-only pbpaste fallback; Darwin now requires both `osascript` and `pbpaste`, combining full image and text support in a single `DarwinClipboard` implementation (contributed by [@ntavelis](https://github.com/ntavelis))
- Clipboard images are now normalised to PNG at ingestion using `image.Decode` + `png.Encode`, ensuring consistent format across all backends and correct behaviour when pasting into browsers (contributed by [@ntavelis](https://github.com/ntavelis))
- `ClipboardEntry` now carries `imageMimeType` so the frontend renders images with the correct MIME type in data URLs (contributed by [@ntavelis](https://github.com/ntavelis))
- `SetImage` across all clipboard backends now accepts a `mimeType` parameter and advertises the correct type to the clipboard (contributed by [@ntavelis](https://github.com/ntavelis))
- Shared clipboard utilities (`isImageFile`, `clipboardTypes`, `parseClipboardTypes`) extracted to a common file used by all backends (contributed by [@ntavelis](https://github.com/ntavelis))

### Fixed

- macOS clipboard text detection corrected; cross-platform image file copy support improved (contributed by [@K53N0](https://github.com/K53N0))
- Sentinel errors added for mDNS registration and browse failures for cleaner error handling (contributed by [@K53N0](https://github.com/K53N0))

## [0.1.4] - 2026-04-07

### Fixed

- AUR PKGBUILD now uses versioned filenames for architecture-specific binaries to prevent stale yay cache across upgrades

## [0.1.3] - 2026-04-07

### Fixed

- AUR package checksums and `pkgrel` corrected

## [0.1.2] - 2026-04-07

### Added

- AUR package `omaclip-bin` for easy installation on Arch Linux

### Fixed

- webkit2gtk package names corrected in install instructions for Arch Linux and Alpine

## [0.1.1] - 2026-04-06

### Fixed

- VCS short hash now correctly embedded in the binary version string (`--version` now shows `vX.Y.Z+shortHash` as intended)

## [0.1.0] - 2026-04-06

### Changed

- Renamed all internal references from `clipmaster` to `omaclip` (env vars, config path, mDNS service type, HTTP headers)
- Updated GitHub repository URL to `rhemvi/omaclip`

## [0.0.6] - 2026-04-06

### Changed

- Project renamed from Omaclip to Omaclip

## [0.0.5] - 2026-04-05

### Fixed

- Corrected help text for `--clipboard-poll-interval` flag

## [0.0.4] - 2026-04-05

### Changed

- Updated Go dependencies to latest minor/patch versions
- App version is now embedded in the binary as `vX.Y.Z+shortHash` (or `+shortHash.dirty` for unclean builds)

## [0.0.3] - 2026-04-05

### Added

- Log selected clipboard backend at startup
- Known limitations section in README documenting GNOME/Mutter Wayland focus flicker

### Changed

- Default clipboard poll interval from 500ms to 2s
- Default remote clipboards poll interval from 1s to 2s
- Darwin osascript backend is now a top-level case in the selection order, preferred over pbpaste

### Fixed

- Clipboard monitor now falls back to polling when `wl-paste --watch` exits immediately on compositors without `wlr-data-control` support (e.g. GNOME/Mutter)

## [0.0.2] - 2026-04-05

### Changed

- Wayland clipboard monitoring now uses `wl-paste --watch` instead of polling, with automatic fallback to polling if the watcher fails to start

### Fixed

- Passphrase setup screen now shows the actual config file path instead of a hardcoded default

## [0.0.1] - 2026-04-04

This is the initial release.

A desktop clipboard manager for Omarchy, works in Linux and macOS. It tracks your clipboard's history, lets you browse and copy items and is designed for a keyboard-first workflows.

When you run it on multiple machines peers will form a secure mesh, where they will auto-discover each other on the local network and share their clipboards.

It works on Linux and macOS, but it loves Omarchy, hot-reloading its color scheme the moment your OS theme changes.

### Added

- In-memory clipboard history text and images (PNG), up to 50 items (configurable)
- Keyboard navigation with shortcuts for quick copying (Ctrl+1..9)
- Expandable entries for viewing long text or larger image previews
- Live Omarchy theme support, colors update automatically when you switch themes
- Secure multi-machine sync, peers discover each other via mDNS and sync over HTTPS with certificate validation and a shared passphrase; only machines with the same passphrase can connect
