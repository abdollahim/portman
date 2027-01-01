# Changelog

All notable changes to this project are documented here.
The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

## [0.10.0] - 2027-01-01

### Added
- Connection pool on the client (`pool.enabled`, off by default). The client keeps a small number of warm TLS connections to the bridge, so a new local connection can use one without waiting for a handshake. Each warm connection serves one local connection and is then closed, so the wire protocol and the server are unchanged.
- `pool.size` (default 4) and `pool.idle_timeout` (default 60s). Warm connections are created only when a client uses the inside server, and unused ones close after the timeout.

### Notes
- Pool is off by default. Enabling it changes only timing, not the traffic.

## [0.9.0] - 2026-12-27

### Added
- Startup errors name the fix. A permission problem on a log, state, or config path, a port already in use, a JSON number with a leading zero, and a missing file each print one line that says what to change.
- Readiness warnings at startup: when a config or key file is not readable by the `portman` user, the journal says which file and the command to fix it.
- Releases are signed. Each release has `SHA256SUMS` and `SHA256SUMS.minisig2`, made with an offline key. `portman.pub` in the repository is the public key. The README explains how to verify.

## [0.8.2] - 2026-12-26

### Added
- `stats.categories.enabled` switch (off by default). When off, the client reads no VLESS header and behaves exactly as before 0.8.0.

### Fixed
- Config validation tests for categories now run with the block enabled, so the checks they describe are the ones that run.

## [0.8.1] - 2026-12-26

### Added
- `stats.categories.enabled` switch (off by default). When off, the client reads no VLESS header, so behavior matches 0.7.x.

## [0.8.0] - 2026-12-26

### Added
- Per-device accounting. The client reads the VLESS request header (version byte and 16-byte UUID) at the start of each tunnel connection, maps the UUID to a label through `stats.categories`, and counts that connection's bytes under the label. Bytes are forwarded unchanged.
- `stats.categories` config: groups of devices, each with a UUID, a label, and an optional `client` note. Unknown UUIDs go to `unknown_label`.
- The daily report lists each device's traffic for today, under its group, with its client note.
- Labels, not UUIDs, appear in logs and reports.

### Notes
- Portman now reads the first 17 bytes of each tunnel connection. It is no longer protocol-neutral on the client side.

## [0.7.9] - 2026-12-26

### Added
- Release notes now come from the changelog, and the publish script (`scripts/publish.ps1`) builds, checks, and publishes each version. The release title includes the project name.

### Changed
- `release.ps1` is replaced by `scripts/publish.ps1`. The test gate runs inside the publish script for each tag.

## [0.7.8] - 2026-12-26

### Added
- `-check-config` flag: validates a config file, prints every problem (errors and warnings), and exits without starting the service. It reports JSON syntax errors, leading-zero numbers, listen addresses below port 1024 (which the service user cannot bind), and two listeners on the same port.

## [0.7.7] - 2026-12-16

### Changed
- The bridge TLS handshake check reports the stage where the attempt stopped: TCP connect, waiting for the server's reply, or receiving the reply. Each report line includes the bytes sent and received, the time to the first reply, and the error category (timeout, connection reset by peer, connection closed by peer, certificate error).

### Added
- `HandshakeResult` carries the phase, cause, and byte counts for each attempt, and `HandshakeLine` formats them. Tests cover a successful handshake and a closed port.

## [0.7.6] - 2026-12-16

### Added
- Connectivity checks include a bridge TLS handshake probe, so each report shows whether the bridge's TLS handshake completes, not only whether ping answers.
- `internal/checks/handshake.go` and its tests.

## [0.7.5] - 2026-12-15

### Added
- `notify.send_at` and `checks.send_at` accept a list of times, so the traffic report and the connectivity check can run several times a day. A single string still works.
- `internal/schedule` package: one scheduler for daily, weekday, and multi-time jobs, with tests.

### Changed
- The traffic report header shows the send time, for example `portman report 2026-12-15 13:00 (Asia/Tehran)`.
- The traffic report and the connectivity check use the same scheduler.

## [0.7.4] - 2026-12-03

### Changed
- Daily report shows each server's version in its header, for example `INSIDE 0.7.4 (ens160)`. The foreign version comes from its stats endpoint.

## [0.7.3] - 2026-12-02

### Changed
- Daily report is shorter: one line each for today and yesterday, showing the whole-server total with the bridge and other shares in brackets. The billing cycle shows its total against the limit. Connection counts are no longer in the report; they remain in the logs.

## [0.7.2] - 2026-11-28

### Changed
- Daily report shows whole-server traffic from the network interface (in + out) as the billing figure, then splits it into portman bridge traffic and other traffic (SSH, panel, OS updates, direct clients). This applies to today, yesterday, and the billing cycle.
- The cycle limit line states that it is the whole-server billable figure.
- README: restored the traffic stats section, which was missing from the 0.7.1 README.

### Added
- Test that the report separates portman traffic from other traffic.

## [0.7.1] - 2026-11-27

### Added
- `-v` as a short alias for `-version`.

### Notes
- No behavior change. Adds a test for the version string.

## [0.7.0] - 2026-11-27

### Added
- Connectivity checks on the inside server: the `checks` config section sets the days, time, time zone, and targets file. Each address gets one ping and one DNS query over UDP. The report shows `OK`, `PARTIAL`, or `DOWN` per address and a summary line.
- `-checks-now` runs one check, sends it, and exits.
- `notify.provider` (`bale` or `telegram`) selects the default bot API host.
- Targets file in JSON, grouped by name, validated when loaded and read on every run.

### Changed
- Client unit grants `CAP_NET_RAW` as an ambient capability, so `ping` works under `NoNewPrivileges`.
- README: file ownership and permission steps for `/etc/portman`, and troubleshooting for targets file access.

### Notes
- DNS results depend on the resolver. Some ISP resolvers refuse queries from outside their network, which shows as `DNS no answer` and `PARTIAL`.

## [0.6.2] - 2026-11-26

### Added
- Test confirming that each server keeps its own billing cycle.

### Changed
- Documentation: `timezone`, `billing_day`, `monthly_limit_gb`, and `count_mode` are set per server to match that server's provider.

## [0.6.0] - 2026-11-26

### Added
- `stats.billing_day` (1 to 28, default 1): each server sets its own reset day. The report's cycle totals start on that day.

## [0.5.1] - 2026-11-24

### Changed
- Example configs are now `examples/server.json` and `examples/client.json`.
- Service units use `StateDirectory` and `LogsDirectory`, so systemd creates `/var/lib/portman` and `/var/log/portman` owned by `portman`.
- Example stats endpoint moved to port 8444. Some networks block 4444. The port is set by `stats.listen_addr` and `notify.foreign_stats_addr`, so no code change was needed.
- README rewritten as a setup guide: service account, directories, certificates, firewall, 3X-UI configuration, daily report, operations, and troubleshooting.

### Notes
- No Go code changed in 0.5.1. Binaries built from 0.5.0 run the same code.

## [0.5.0] - 2026-11-24

### Added
- Daily traffic report sent to a Bale bot from the inside server at `notify.send_at`.
- Per-day counters on both servers: interface traffic (what providers bill) and bridge traffic (tunnel only), saved to a state file that survives restarts.
- Foreign server serves its counters over mutual TLS at `stats.listen_addr`. The endpoint is refused unless `client_ca_file` is set.
- `monthly_limit_gb` and `count_mode` show month-to-date usage against a limit.
- `-report-now` sends one report and exits.
- Registered secrets (the bot token) are redacted from all log lines and errors.

## [0.4.0] - 2026-11-24

### Added
- `max_connections` (default 256): caps concurrent connections per process. Extra connections are dropped with a warning.
- `idle_timeout` (default `5m`): closes a relayed connection after no data has moved in either direction for this long.
- Startup warning when a config, log, or private key file is readable by users other than its owner and group.
- Private key blocks are redacted from log lines.
- Tests for the connection limit, the idle timeout, the config defaults and validation, and log redaction.

### Changed
- New log files are created with mode `0640` (was `0644`).
- When one direction of a relay ends, the other gets the drain timeout to finish, then both sides are closed. The result is the same as before, but the implementation no longer relies on connection deadlines.
- Connections closed by the idle timeout or by the drain timeout are logged at info or debug level, not as warnings.

## [0.3.0] - 2026-11-23

### Added
- ROADMAP.md with planned versions: client authentication, hardening, daily Telegram report, release trust, connection reuse.
- Optional mutual TLS. On the server, `client_ca_file` requires clients to present a certificate signed by that CA. On the client, `client_cert_file` and `client_key_file` supply the certificate.
- Config validation for the new fields: the certificate and key must be set together, and each field is accepted only in the mode that uses it.
- Tests for mutual TLS: a valid client is accepted, and a client with no certificate or with a certificate from another CA is rejected.

### Changed
- README updated for v0.2.0: current build and config paths, service templates, tests, reliability and logging notes.
- README: example setup for both servers, including portman configs and 3X-UI inbound, outbound, and routing steps.
- README: user-facing security section covering firewall rules, loopback backend, bridge identity, unprivileged service, file permissions, panel and SSH hardening, and checksum verification.

## [0.2.0] - 2026-11-20

### Added
- (keep the items you listed under Unreleased → Added)
- `-version` flag prints the version, commit, and build time.

### Changed
- (keep the items you listed under Unreleased → Changed)

### Notes
- Tested end to end with one inside/foreign pair. Still experimental.

### Added
- Unit tests for config loading and validation, and for logging levels.
- Integration test for the server: TLS handshake, forwarding to a backend, and an echo round trip.
- `release.ps1` runs `go test` before building.
- Versioning section in the README.

## [0.1.0] - 2026-11-20

### Added
- TLS client and server modes, selected by config.
- Per-connection IDs and per-direction byte counts in the logs.
- Startup checks for the remote TCP port and TLS handshake (log only).
- Config validation with clear error messages.
- Half-close handling and a drain timeout, so one finished direction does not hang the other.
- Minimum TLS 1.2 on both sides.
- `-version` flag prints the version, commit, and build time.

### Changed
- Client retries the TLS connection up to 3 times, waiting 1s and then 2s, before it drops a local connection.
- Logs include microsecond timestamps, the local port used for each tunnel, and the time each TLS dial took.