# scripts/deploy.ps1 - upload a release binary to a server and restart its service
#
#   .\scripts\deploy.ps1 -Role client -Target user@inside-host -Version 0.9.0
#   .\scripts\deploy.ps1 -Role server -Target user@foreign-host -Version 0.9.0
#
# -Role      client (portman-client, /etc/portman/client.json) or server (portman-server)
# -Target    SSH target, user@host. Key-based login is expected; no password is stored here.
# -Version   the release version, matching a file in dist\ (portman-<version>-linux-amd64)
# -Port      optional SSH port (default 22)
param(
    [Parameter(Mandatory)][ValidateSet("client", "server")][string]$Role,
    [Parameter(Mandatory)][string]$Target,
    [Parameter(Mandatory)][string]$Version,
    [int]$Port = 22
)
$ErrorActionPreference = "Stop"
Set-Location -Path (Join-Path $PSScriptRoot "..")

$unit   = "portman-$Role"
$cfg    = "/etc/portman/$Role.json"
$local  = "dist\portman-$Version-linux-amd64"
$remote = "/tmp/portman-$Version"
$sshOpts = @("-p", $Port, "-o", "BatchMode=yes", "-o", "ConnectTimeout=10")

function Step($n, $text) { Write-Host ""; Write-Host "[$n] $text" -ForegroundColor Cyan }
function Run-Remote($cmd) {
    $out = & ssh @sshOpts $Target $cmd 2>&1
    if ($LASTEXITCODE -ne 0) { throw "remote command failed: $cmd`n$out" }
    return $out
}

Step 1 "check the local binary and its checksum"
if (-not (Test-Path $local)) { throw "missing $local; run scripts\publish.ps1 first" }
$localHash = (Get-FileHash -Algorithm SHA256 $local).Hash.ToLower()
Write-Host "    file:    $local"
Write-Host "    sha256:  $localHash"

Step 2 "connect and check the server"
$who = Run-Remote "whoami && hostname && uname -m && systemctl is-active $unit || true"
$who | ForEach-Object { Write-Host "    $_" }

Step 3 "show the running version before the change"
$before = Run-Remote "/usr/local/bin/portman -v 2>/dev/null || echo 'not installed'"
Write-Host "    $before"

Step 4 "stop the current service"
Run-Remote "sudo systemctl stop $unit" | Out-Null
$state = Run-Remote "systemctl is-active $unit || true"
Write-Host "    state: $state"

Step 5 "upload the new binary"
& scp -P $Port -o BatchMode=yes $local "${Target}:${remote}"
if ($LASTEXITCODE -ne 0) { throw "upload failed" }
$remoteHash = (Run-Remote "sha256sum $remote | cut -d' ' -f1").Trim()
if ($remoteHash -ne $localHash) { throw "checksum mismatch after upload: local $localHash, remote $remoteHash" }
Write-Host "    upload verified, checksum matches"

Step 6 "install with the right owner and mode"
Run-Remote "sudo install -m 0755 -o root -g root $remote /usr/local/bin/portman && rm -f $remote" | Out-Null
$mode = Run-Remote "stat -c '%U:%G %a %n' /usr/local/bin/portman"
Write-Host "    $mode"

Step 7 "check the config before starting"
$check = Run-Remote "sudo -u portman /usr/local/bin/portman -config $cfg -check-config; echo exit=`$?"
$check | ForEach-Object { Write-Host "    $_" }
if (($check -join " ") -match "exit=1") { throw "config check failed; the service was left stopped" }

Step 8 "start the service"
Run-Remote "sudo systemctl reset-failed $unit 2>/dev/null; sudo systemctl start $unit" | Out-Null
Start-Sleep -Seconds 5
$active = Run-Remote "systemctl is-active $unit || true"
Write-Host "    state: $active"

Step 9 "confirm the new version and the startup log"
$after = Run-Remote "/usr/local/bin/portman -v"
Write-Host "    $after"
$log = Run-Remote "sudo journalctl -u $unit -n 8 --no-pager"
$log | ForEach-Object { Write-Host "    $_" }

if ($active.Trim() -ne "active") { throw "service is not active after start; check the journal above" }
Write-Host ""
Write-Host "done: $unit is running $Version on $Target" -ForegroundColor Green