# Roadmap

This file lists planned work. Each item becomes a release when it's finished, tested, and recorded in [CHANGELOG.md](CHANGELOG.md). Items can change order or scope.

## Done

- **0.1.0**: TLS tunnel, server and client modes, logging, startup checks, config validation.
- **0.2.0**: Dial retry, timing logs, `-version` flag, unit and integration tests, release script with test gate.
- **0.3.0**: Optional mutual TLS. The server requires client certificates when `client_ca_file` is set, and existing configs keep working unchanged.
- **0.4.0**: Connection limit, idle timeout, log file permissions with startup warnings, private key redaction in logs.
- **0.5.0**: Daily traffic report to Bale covering both servers, per-day counters, monthly limit tracking.
- **0.5.1**: Examples renamed to `examples/`, service units create their state and log directories, README setup guide, stats endpoint on port 8444.
- **0.6.0**: Billing cycle reset day (`stats.billing_day`, 1 to 28), so monthly totals start on the provider's reset day.
- **0.6.1**: `billing_day` accepts 1 to 31. In shorter months, the cycle starts on the last day.
- **0.6.2**: Billing settings documented per server, with a test that each server keeps its own cycle.
- **0.7.0**: Connectivity checks: scheduled ping and DNS report through the bot, targets in a JSON file, `-checks-now`, `checks` config section.
- **0.7.1**: `-v` as a short alias for `-version`, with a test for the version string.
- **0.7.2**: Daily report separates whole-server traffic (the billing figure) from portman bridge traffic and other traffic.
- **0.7.3**: Shorter daily report: one line per period, with the bridge and other shares in brackets.
- **0.7.4**: Daily report shows each server's version in its header.
- **0.7.5**: `send_at` accepts a list of times for the traffic report and connectivity checks.
- **0.7.6**: Connectivity checks include a bridge TLS handshake probe.
- **0.7.7**: Handshake probe reports the stage where it stopped, with byte counts, timing, and error category.
- **0.7.8**: `-check-config` validates a config and reports every problem without starting the service.
- **0.8.0**: Per-device accounting from the VLESS header. The client labels each tunnel connection by its UUID, and the report shows each device under its bridge group.
- **0.8.1**: Per-device accounting is behind an `enabled` switch, off by default. When off, the client reads no VLESS header and behaves as in 0.7.x.
- **0.8.2**: Fixed the categories validation tests so they run with the block enabled.
- **0.9.0** (part 1): Startup errors name the fix, and readiness warnings flag files the `portman` user cannot read.

## Next

### 0.9.0 (part 2): Release trust

Planned:
- Signed release files (for example with `cosign` or `minisign`), with verification steps in the README.
- The release page lists the verification command next to the checksum table.

### 0.10.0: Connection reuse

Problem: each local connection pays a new TLS handshake, which adds about 250 ms on a long link.

Planned:
- Keep a small pool of warm TLS connections to the server and reuse them for new local connections.
- Idle connections in the pool close after a timeout.
- Measured before and after with the `dial took` log lines, so the change is justified by numbers.

## Later

- Ping-only checks per group, so resolvers that refuse outside DNS queries don't show as `PARTIAL`.
- A fallback transport for the stats endpoint (over the bridge port or 443 under a path) if a port is blocked on the network.
- Multiple backends or multiple bridges per client, with failover.
- Native Windows service support.
- A Bale or Telegram alert when a server stops reporting.

## Criteria for 1.0.0

Version 1.0.0 is for when the project meets all of these:

- Client authentication and hardening are in place and tested.
- The bridge has run for a sustained period on real traffic without a crash or a stuck connection.
- The configuration format is stable, and changes are documented in the changelog with a migration path.
- The security model and its limits are documented in the README.
- The release files are signed and the verification steps are documented.