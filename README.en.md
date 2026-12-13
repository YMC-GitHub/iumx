# iumx

A small cross‑platform-friendly CLI to bootstrap and inspect WSL on Windows. It wraps common `dism.exe`, `wsl.exe`, and PowerShell operations behind a single `--cmd` interface, with `--dry-run` support and proper UTF‑16 output decoding for Chinese consoles.

## Features

- Enable WSL and Virtual Machine Platform Windows features via `dism.exe`
- Restart the machine (force)
- Set the default WSL version to 2
- List all installed WSL distributions
- Write `%USERPROFILE%\.wslconfig` to enable NAT networking with `Default Switch`
- `--dry-run` for all mutating commands
- Handles BOM‑less UTF‑16LE / UTF‑16BE / UTF‑8 output from `wsl.exe` and `dism.exe` so Chinese output is no longer garbled

## Install / Build

```bash
# on Windows
go build -o iumx.exe cmd/iumx/main.go

# cross-compile from Linux/macOS
GOOS=windows GOARCH=amd64 go build -o iumx.exe cmd/iumx/main.go
```

## Usage

```text
iumx --cmd <command> [options]
iumx help <command>
```

### Options

| Flag | Description | Default |
|---|---|---|
| `-c, --cmd` | Command to run | `feature/enable` |
| `--dry-run` | Preview only, do not execute or write | `false` |
| `-h, --help` | Show help | |
| `-v, --version` | Show version | |
| `--author` | Show author info | |

### Commands

#### `feature/enable`

Enable the two Windows features required for WSL 2. Requires administrator privileges.

```powershell
iumx --cmd feature/enable
iumx --cmd feature/enable --dry-run
```

Internally runs:

```bat
dism.exe /online /enable-feature /featurename:Microsoft-Windows-Subsystem-Linux /all /norestart
dism.exe /online /enable-feature /featurename:VirtualMachinePlatform /all /norestart
```

#### `pc/restart`

Force restart the computer.

```powershell
iumx --cmd pc/restart
iumx --cmd pc/restart --dry-run
```

#### `wsl/v2/enable`

Set the default WSL version to 2.

```powershell
iumx --cmd wsl/v2/enable
```

Internally runs:

```bat
wsl --set-default-version 2
```

#### `wsl/ms/list`

List all installed WSL distributions.

```powershell
iumx --cmd wsl/ms/list
```

Internally runs:

```bat
wsl --list --all
```

#### `wsl/nw/nat/enable`

Write `%USERPROFILE%\.wslconfig` to enable NAT networking with `Default Switch`.

```powershell
iumx --cmd wsl/nw/nat/enable --dry-run
iumx --cmd wsl/nw/nat/enable
```

File content written:

```ini
[wsl2]
networkingMode=nat
vmSwitch=Default Switch
```

After writing, run `wsl --shutdown` to apply the change.

## Help

```text
iumx help
iumx help feature/enable
iumx help pc/restart
iumx help wsl/v2/enable
iumx help wsl/ms/list
iumx help wsl/nw/nat/enable
```

## Notes

- `feature/enable` and `pc/restart` require administrator privileges.
- `wsl/*` commands require WSL to be installed; on non‑Windows platforms they will fail with "executable not found".
- Output decoding: `wsl.exe` returns **BOM‑less UTF‑16LE** on some systems. `iumx` detects this heuristically (high `0x00` byte ratio), and also sets `WSL_UTF8=1` for child processes when supported. `dism.exe` output goes through the same decoder.

## Version

`v2026.12.13`

## Author

ymc-github <yemiancheng1993@163.com> (https://github.com/ymc-github)