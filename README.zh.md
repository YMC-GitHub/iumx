# iumx

一个用于在 Windows 上初始化与查看 WSL 的小型命令行工具。它把常用的 `dism.exe`、`wsl.exe` 和 PowerShell 操作封装在统一的 `--cmd` 接口下，支持 `--dry-run` 预览，并正确处理 UTF‑16 输出，解决中文控制台乱码问题。

## 功能特性

- 通过 `dism.exe` 启用 WSL 与虚拟机平台两个 Windows 功能
- 强制重启计算机
- 设置 WSL 默认版本为 2
- 列出所有已安装的 WSL 发行版
- 写入 `%USERPROFILE%\.wslconfig`，使用 `Default Switch` 启用 NAT 网络
- 所有会修改系统的命令均支持 `--dry-run` 预览
- 兼容 `wsl.exe` / `dism.exe` 输出的无 BOM UTF‑16LE、UTF‑16BE、UTF‑8，中文输出不再乱码

## 安装 / 编译

```bash
# Windows 本机编译
go build -o iumx.exe cmd/iumx/main.go

# 在 Linux/macOS 交叉编译
GOOS=windows GOARCH=amd64 go build -o iumx.exe cmd/iumx/main.go
```

## 用法

```text
iumx --cmd <命令> [选项]
iumx help <命令>
```

### 选项

| 参数 | 说明 | 默认值 |
|---|---|---|
| `-c, --cmd` | 要执行的命令 | `feature/enable` |
| `--dry-run` | 仅预览，不执行、不落盘 | `false` |
| `-h, --help` | 显示帮助 | |
| `-v, --version` | 显示版本 | |
| `--author` | 显示作者信息 | |

### 命令

#### `feature/enable`

启用 WSL 2 所需的两个 Windows 功能，需要管理员权限。

```powershell
iumx --cmd feature/enable
iumx --cmd feature/enable --dry-run
```

内部执行：

```bat
dism.exe /online /enable-feature /featurename:Microsoft-Windows-Subsystem-Linux /all /norestart
dism.exe /online /enable-feature /featurename:VirtualMachinePlatform /all /norestart
```

#### `pc/restart`

强制重启计算机。

```powershell
iumx --cmd pc/restart
iumx --cmd pc/restart --dry-run
```

#### `wsl/v2/enable`

设置 WSL 默认版本为 2。

```powershell
iumx --cmd wsl/v2/enable
```

内部执行：

```bat
wsl --set-default-version 2
```

#### `wsl/ms/list`

列出所有已安装的 WSL 发行版。

```powershell
iumx --cmd wsl/ms/list
```

内部执行：

```bat
wsl --list --all
```

#### `wsl/nw/nat/enable`

写入 `%USERPROFILE%\.wslconfig`，使用 `Default Switch` 启用 NAT 网络。

```powershell
iumx --cmd wsl/nw/nat/enable --dry-run
iumx --cmd wsl/nw/nat/enable
```

写入内容：

```ini
[wsl2]
networkingMode=nat
vmSwitch=Default Switch
```

写入后执行 `wsl --shutdown` 使配置生效。

## 帮助

```text
iumx help
iumx help feature/enable
iumx help pc/restart
iumx help wsl/v2/enable
iumx help wsl/ms/list
iumx help wsl/nw/nat/enable
```

## 注意事项

- `feature/enable` 与 `pc/restart` 需要管理员权限。
- `wsl/*` 系列命令需要已安装 WSL；在非 Windows 平台上会因“可执行文件未找到”而失败。
- 输出解码：部分系统上 `wsl.exe` 输出为**无 BOM 的 UTF‑16LE**。`iumx` 通过启发式判断（`0x00` 字节占比）识别并解码；同时为子进程设置 `WSL_UTF8=1`（新版 WSL 支持时直接输出 UTF‑8）。`dism.exe` 的输出走同一解码逻辑。

## 版本

`v2026.12.13`

## 作者

ymc-github <yemiancheng1993@163.com> (https://github.com/ymc-github)