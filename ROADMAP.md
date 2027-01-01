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
- **0.9.0**: Startup errors name the fix and readiness warnings flag files the `portman` user cannot read. Releases are signed: each has `SHA256SUMS` and `SHA256SUMS.minisig2`, made with an offline key, and the release page lists the verification command next to the checksum table.
- **0.10.0**: Connection pool on the client, off by default. Warm TLS connections are reused for new local connections. Measured on the real bridge before it is enabled by default.

## Next

### 0.11.0: Decide the pool default from measurements

Problem: the pool is off by default, and we don't yet know whether it helps on the real path.

Planned:
- Run the pool-off and pool-on measurements on the real bridge and record the numbers in the changelog.
- If the pool clearly reduces first-request time, set `pool.enabled` to `true` in `examples/client.json`. Otherwise keep it off and note the result.

### 0.12.0: Ping-only checks per group

Problem: resolvers that refuse outside DNS queries show as `PARTIAL`, even when the host is up.

Planned:
- A group can set `"dns": false` in the targets file, so its addresses are checked with ping only.
- The report status reflects the checks the group actually runs.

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