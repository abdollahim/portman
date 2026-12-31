# Diagnostics

This guide checks the setup in order: ownership and permissions, the services, the TLS handshake, and the scheduled checks. Run each step on the server named in it. Replace the placeholders (`bridge.example.com`, `INSIDE_IP`, `FOREIGN_IP`) with your own values.

## 1. Ownership and permissions

portman runs as the unprivileged `portman` user and group. Every path it reads or writes must match what the service needs.

| Path | Owner | Mode | Why |
|---|---|---|---|
| `/usr/local/bin/portman` | `root:root` | `755` | Binary, not written by the service |
| `/etc/portman` | `root:portman` | `750` | Configs and keys, readable by the service |
| `/etc/portman/*.json`, `*.key` | `root:portman` | `640` | Contain tokens and keys |
| `/etc/portman/*.pem` | `root:portman` | `644` | Public certificates |
| `/etc/portman/tls` (foreign) | `root:portman` | `750` | Server certificate folder |
| `/var/lib/portman` | `portman:portman` | `750` | State file, written by the service |
| `/var/log/portman` | `portman:portman` | `750` | Logs, written by the service |
| `/var/log/portman/*.log` | `portman:portman` | `640` | Log files |

Check the paths on the inside server:

```bash
sudo ls -ld /etc/portman /var/log/portman /var/lib/portman
sudo ls -l /etc/portman/ /var/log/portman/ /var/lib/portman/
ls -l /usr/local/bin/portman
```

On the foreign server, also check `/etc/portman/tls`.

Confirm the service user can read and write what it needs:

```bash
sudo -u portman test -r /etc/portman/client.json && echo "client.json ok"
sudo -u portman test -r /etc/portman/client.key && echo "key ok"
sudo -u portman test -r /etc/portman/targets.json && echo "targets ok"
sudo -u portman test -w /var/lib/portman && echo "state dir ok"
sudo -u portman test -w /var/log/portman && echo "log dir ok"
```

Each line must print its message. On the foreign server, test `server.json` and `tls/privkey.pem` instead.

Find files that have the wrong owner:

```bash
sudo find /etc/portman /var/lib/portman /var/log/portman -not -user root -not -user portman
```

This should print nothing. A file listed here is usually left over from a root-run command. Fix its owner before restarting the service:

```bash
sudo chown -R portman:portman /var/lib/portman /var/log/portman
sudo chown root:portman /etc/portman/<file>
```

Use the `chown` that matches the file: `portman:portman` for state and logs, `root:portman` for configs and keys. Read the `ls` output before changing anything.

Do not run portman as root for manual tests. Use `sudo -u portman`, so any file it creates is owned by the service user from the start.

## 2. Service status

On each server:

```bash
systemctl is-active portman-client      # or portman-server
ps -o user=,pid=,cmd= -p $(systemctl show -p MainPID --value portman-client)
sudo journalctl -u portman-client -n 20 --no-pager
```

Expected:

- `active`, and the process user is `portman`.
- The journal shows `starting portman`, then `startup check` lines marked OK.

A service stuck in `activating` or `auto-restart` means it exits on startup. The journal names the cause, usually a permission, a config error, or a missing file.

### Common startup errors

| Journal message | Cause | Fix |
|---|---|---|
| `Failed to open log file: permission denied` | Log file owned by root | Section 1: `chown portman:portman` on the log |
| `open stats state: ... permission denied` | State file owned by root | Section 1: `chown -R portman:portman /var/lib/portman` |
| `Text file busy` | An open file handle on the binary, often a leftover `scp` session | Close the session, then `install` the binary again |
| `status=126` | Binary not executable or busy | Check `ls -l /usr/local/bin/portman` |
| `decode config: invalid character` | JSON error, often a number with a leading zero | Write `1`, not `01` |
| `invalid config: ...` | A setting is wrong for the server's role | Fix the named field |

## 3. Binary version

```bash
/usr/local/bin/portman -v
```

Confirm the version and commit match the release you installed. If `-v` reports `Text file busy`, a process still holds the old binary. Find the holder with `sudo lsof /usr/local/bin/portman`.

## 4. TLS handshake

The handshake is the test that matters. It shows whether the bridge's TLS connection completes, which ping and TCP do not.

From the inside server, against the bridge port:

```bash
timeout 15 openssl s_client -connect bridge.example.com:4443 -servername bridge.example.com </dev/null 2>&1 | grep -E "Verify return|Terminated|errno"
```

- `Verify return code: 0 (ok)`: the handshake completed.
- `Terminated` with no output: the server didn't answer in time. Check the path, the firewall rules for the inside server's IP, and the server's own status.

Test the TCP connection and the stats port separately:

```bash
timeout 10 bash -c 'exec 3<>/dev/tcp/bridge.example.com/4443' && echo "TCP 4443 open" || echo "TCP 4443 blocked"
timeout 10 bash -c 'exec 3<>/dev/tcp/bridge.example.com/8444' && echo "TCP 8444 open" || echo "TCP 8444 blocked"
```

Check the server's certificate names match what the client expects:

```bash
sudo openssl x509 -in /etc/portman/tls/fullchain.pem -noout -ext subjectAltName -enddate
```

The name must match `server_name` in the client config, and the expiry must be in the future.

On the foreign server, check the listeners:

```bash
sudo ss -tlnp | grep -E ':4443|:8444|:10000'
```

Expected: portman on `:4443` and `:8444`, and the 3X-UI backend on `127.0.0.1:10000`.

## 5. Scheduled checks and reports

The inside server sends a connectivity report at each `checks.send_at` time, and a traffic report at each `notify.send_at` time. Each connectivity report ends with a bridge handshake line.

Run one check now, as the service user:

```bash
cd / && sudo -u portman /usr/local/bin/portman -config /etc/portman/client.json -checks-now; echo "exit=$?"
```

Expected: `exit=0`, and a message in the bot ending with `bridge TLS handshake (...): OK in ...` or `FAILED after ...`.

If the check exits with an error, the message names the cause. Permission errors appear here too, so run Section 1 first.

Send a traffic report now:

```bash
cd / && sudo -u portman /usr/local/bin/portman -config /etc/portman/client.json -report-now; echo "exit=$?"
```

Expected: `exit=0`, and a traffic report in the bot.

Check when the next run is scheduled:

```bash
sudo journalctl -u portman-client -n 50 --no-pager | grep -E "next connectivity|next report"
```

## 6. What to report when asking for help

When a check or the service fails, collect these and share them with the project:

- `/usr/local/bin/portman -v`
- The result of `systemctl is-active` for the service
- The last 20 journal lines of the service
- The output of the Section 1 `ls` and `find` commands (with real paths, but without tokens or addresses you don't want public)
- The result of the Section 4 handshake test

Never share the bot token, the `client.key`, or the contents of `/etc/portman/*.json`.