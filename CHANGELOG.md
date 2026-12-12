# Changelog

All notable changes to this project are documented in this file. The format is
based on [Keep a Changelog](https://keepachangelog.com/en/2.0.0/), and this
project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
Versions up to 0.11.2 have no entries here.

## [Unreleased]

### Changed

- **Breaking:** in http mode, an MCP request that arrives over a loopback address with a `Host` other than localhost gets 403. A reverse proxy on the same host sends the server's address as `Host` and the original one in `X-Forwarded-Host`, as the Helm chart's proxy does. This includes a proxy in front of the NixOS module, which listens on 127.0.0.1 by default.
- In http mode, an MCP POST whose `Content-Type` is not `application/json` gets 415.

### Security

- The server is built with Go 1.27.5, golang.org/x/net 0.64.0 and the MCP Go SDK 1.6.1, which fix the vulnerabilities govulncheck reports in the versions before, among them GO-2026-5771 (DNS rebinding) and GO-2026-4773 (cross-site tool execution).

## [0.17.0] - 2026-12-12

### Added

- `-attachment-url-ttl` sets how long a signed attachment link works. The NixOS module sets it with `services.jmap-mcp.attachmentURLTTL`, the Helm chart with `jmap.attachmentURL.ttl`.

### Changed

- Signed attachment links expire 5 minutes after issuance by default, where they expired after 30 seconds.

## [0.16.0] - 2026-12-05

### Added

- A Nix flake: the package, and the NixOS module `services.jmap-mcp`, which runs the server in http mode.

## [0.15.2] - 2026-11-13

### Fixed

- The server names its module version in `serverInfo` in a build made with `go install` or `go tool`, where it named `0.0.0`. A build from a checkout names its pseudo-version, or `(devel)` where Go records none.

## [0.15.1] - 2026-11-10

### Fixed

- `email_get` keeps the quotes of an interleaved HTML reply, as `> ` lines (`> > ` when nested), so answers keep their questions. Only the quoted history after the last new text, and its "On ... wrote:" line, is dropped, as for text bodies.

## [0.15.0] - 2026-11-09

### Added

- `identity_get` shows each identity's text and HTML signatures.

### Changed

- `email_create` appends the sender identity's text signature to the body, below a `-- ` separator, unless the body already ends with it.
- `email_submission_set` without `identity_id` submits with the identity whose address is the draft's From.

### Fixed

- `email_submission_set` refuses a draft without From, which the server would send with no From header.

## [0.14.0] - 2026-11-08

### Added

- `email_create` answers an email named by `in_reply_to`: the draft carries its In-Reply-To and References, and an empty subject or recipient list is taken from it.

### Changed

- `email_create` no longer requires `subject` when `in_reply_to` is set.

## [0.13.0] - 2026-11-08

### Added

- `email_create` takes `identity_id`, the sender identity whose name and address go into From.

### Fixed

- Drafts from `email_create` carry a From header: the first sender identity's, unless `identity_id` names another.

## [0.12.1] - 2026-11-06

### Fixed

- The image runs on arm64: it is published for linux/amd64 and linux/arm64.

## [0.12.0] - 2026-11-06

### Added

- `.deb` packages for amd64 and arm64 in the `sarak.sh` Debian registry and on each release.

### Changed

- **Breaking:** the module path is `sarak.sh/mikluko/jmap-mcp`.
- **Breaking:** the image is `sarak.sh/mikluko/jmap-mcp` and the chart `oci://sarak.sh/mikluko/charts/jmap-mcp`; nothing is published to `ghcr.io` any more.
- The chart's default image repository is `sarak.sh/mikluko/jmap-mcp`.

### Removed

- **Breaking:** the server is no longer published to the MCP Registry as `io.github.mikluko/jmap-mcp`.

[Unreleased]: https://sarak.sh/mikluko/jmap-mcp/compare/v0.16.0...HEAD
[0.17.0]: https://sarak.sh/mikluko/jmap-mcp/compare/v0.16.0...v0.17.0
[0.16.0]: https://sarak.sh/mikluko/jmap-mcp/compare/v0.15.2...v0.16.0
[0.15.2]: https://sarak.sh/mikluko/jmap-mcp/compare/v0.15.1...v0.15.2
[0.15.1]: https://sarak.sh/mikluko/jmap-mcp/compare/v0.15.0...v0.15.1
[0.15.0]: https://sarak.sh/mikluko/jmap-mcp/compare/v0.14.0...v0.15.0
[0.14.0]: https://sarak.sh/mikluko/jmap-mcp/compare/v0.13.0...v0.14.0
[0.13.0]: https://sarak.sh/mikluko/jmap-mcp/compare/v0.12.1...v0.13.0
[0.12.1]: https://sarak.sh/mikluko/jmap-mcp/compare/v0.12.0...v0.12.1
[0.12.0]: https://sarak.sh/mikluko/jmap-mcp/compare/v0.11.2...v0.12.0
