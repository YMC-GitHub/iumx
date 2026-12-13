package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// 版本信息
const Version = "v2026.12.13"
const Author = "ymc-github <yemiancheng1993@163.com> (https://github.com/ymc-github)"

var usage = `WSL 与系统功能配置工具

概要
  {bin} 用于启用 WSL 相关 Windows 功能、设置 WSL 默认版本、查看发行版、
  配置 NAT 网络以及重启计算机。

用法
  {bin} --cmd <命令> [选项]
  {bin} help <命令>

命令
  feature/enable     启用 WSL 与虚拟机平台两个 Windows 功能（dism）
  pc/restart         强制重启计算机
  wsl/v2/enable      设置 WSL 默认版本为 2
  wsl/ms/list        列出所有 WSL 发行版
  wsl/nw/nat/enable  写入 %USERPROFILE%\.wslconfig 设置 NAT 网络

共用参数
  -c, --cmd                   要执行的命令               (默认: feature/enable)
      --dry-run               仅预览，不执行/不落盘
  -h, --help                  显示帮助
  -v, --version               显示版本
      --author                显示作者

示例
  # 启用 WSL 与虚拟机平台功能（需管理员权限）
  {bin} --cmd feature/enable

  # 预览将执行的 dism 命令
  {bin} --cmd feature/enable --dry-run

  # 设置 WSL 默认版本为 2
  {bin} --cmd wsl/v2/enable

  # 列出所有发行版
  {bin} --cmd wsl/ms/list

  # 写入 NAT 配置（先预览）
  {bin} --cmd wsl/nw/nat/enable --dry-run
  {bin} --cmd wsl/nw/nat/enable

  # 重启计算机
  {bin} --cmd pc/restart --dry-run
  {bin} --cmd pc/restart

更多帮助
  {bin} help <命令>
  例如: {bin} help feature/enable
        {bin} help wsl/nw/nat/enable
`

var cmdUsages = map[string]string{
	"feature/enable": `用法: {bin} --cmd feature/enable [--dry-run]

功能：启用 WSL 与虚拟机平台两个 Windows 功能（需管理员权限）。
  dism /online /enable-feature /featurename:Microsoft-Windows-Subsystem-Linux /all /norestart
  dism /online /enable-feature /featurename:VirtualMachinePlatform /all /norestart

适用参数：
  --dry-run               仅打印将执行的命令，不实际执行

示例：
  {bin} --cmd feature/enable
  {bin} --cmd feature/enable --dry-run
`,

	"pc/restart": `用法: {bin} --cmd pc/restart [--dry-run]

功能：强制重启计算机（Restart-Computer -Force）。

适用参数：
  --dry-run               仅打印将执行的命令，不实际执行

示例：
  {bin} --cmd pc/restart
  {bin} --cmd pc/restart --dry-run
`,

	"wsl/v2/enable": `用法: {bin} --cmd wsl/v2/enable [--dry-run]

功能：设置 WSL 默认版本为 2（wsl --set-default-version 2）。

适用参数：
  --dry-run               仅打印将执行的命令，不实际执行

示例：
  {bin} --cmd wsl/v2/enable
`,

	"wsl/ms/list": `用法: {bin} --cmd wsl/ms/list

功能：列出所有 WSL 发行版（wsl --list --all）。

示例：
  {bin} --cmd wsl/ms/list
`,

	"wsl/nw/nat/enable": `用法: {bin} --cmd wsl/nw/nat/enable [--dry-run]

功能：写入 %USERPROFILE%\.wslconfig，设置：
  [wsl2]
  networkingMode=nat
  vmSwitch=Default Switch
写入后建议执行 wsl --shutdown 使配置生效。

适用参数：
  --dry-run               仅打印目标路径与内容，不写入

示例：
  {bin} --cmd wsl/nw/nat/enable
  {bin} --cmd wsl/nw/nat/enable --dry-run
`,
}

// binName 返回当前可执行文件名（去掉 .exe 后缀）
func binName() string {
	name := filepath.Base(os.Args[0])
	name = strings.TrimSuffix(name, ".exe")
	name = strings.TrimSuffix(name, ".EXE")
	if name == "" || name == "." || name == string(filepath.Separator) {
		return "iuma"
	}
	return name
}

func renderHelp(text string) string {
	return strings.ReplaceAll(text, "{bin}", binName())
}

func printCmdHelp(cmd string) {
	if cmd == "" {
		fmt.Fprintf(os.Stderr, renderHelp(usage))
		return
	}
	if text, ok := cmdUsages[cmd]; ok {
		fmt.Fprintf(os.Stderr, renderHelp(text))
		return
	}
	fmt.Fprintf(os.Stderr, "未知命令: %s\n\n", cmd)
	fmt.Fprintf(os.Stderr, renderHelp(usage))
}

func main() {
	if len(os.Args) >= 2 && os.Args[1] == "help" {
		if len(os.Args) >= 3 {
			printCmdHelp(os.Args[2])
		} else {
			printCmdHelp("")
		}
		return
	}

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, renderHelp(usage))
	}

	var (
		cmd     string
		dryRun  bool
		help    bool
		version bool
		author  bool
	)

	flag.StringVar(&cmd, "c", "feature/enable", "")
	flag.StringVar(&cmd, "cmd", "feature/enable", "")
	flag.BoolVar(&dryRun, "dry-run", false, "")
	flag.BoolVar(&help, "h", false, "")
	flag.BoolVar(&help, "help", false, "")
	flag.BoolVar(&version, "v", false, "")
	flag.BoolVar(&version, "version", false, "")
	flag.BoolVar(&author, "author", false, "")

	flag.Parse()

	if help || len(os.Args) == 1 {
		flag.Usage()
		return
	}
	if version {
		fmt.Println(Version)
		return
	}
	if author {
		fmt.Println(Author)
		return
	}

	runCommand(cmd, dryRun)
}

func runCommand(cmd string, dryRun bool) {
	switch cmd {

	case "feature/enable":
		runExternal(dryRun,
			"dism.exe", "/online", "/enable-feature",
			"/featurename:Microsoft-Windows-Subsystem-Linux", "/all", "/norestart")
		runExternal(dryRun,
			"dism.exe", "/online", "/enable-feature",
			"/featurename:VirtualMachinePlatform", "/all", "/norestart")

	case "pc/restart":
		runExternal(dryRun, "powershell.exe", "-NoProfile", "-Command", "Restart-Computer -Force")

	case "wsl/v2/enable":
		runExternal(dryRun, "wsl", "--set-default-version", "2")

	case "wsl/ms/list":
		runExternal(false, "wsl", "--list", "--all")

	case "wsl/nw/nat/enable":
		runWSLNatConfig(dryRun)

	default:
		fmt.Printf("未知命令: %s\n\n", cmd)
		fmt.Fprintf(os.Stderr, renderHelp(usage))
	}
}

// decodeOutput 把外部命令输出转成 UTF-8。
// 兼容：UTF-16LE/BE(带或不带 BOM)、UTF-8(带或不带 BOM)。
// Windows 的 wsl.exe 输出是"无 BOM 的 UTF-16LE"，必须按 0x00 分布判断。
func decodeOutput(b []byte) string {
	if len(b) == 0 {
		return ""
	}

	// 1) 带 BOM 的 UTF-16
	if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
		return decodeUTF16(b[2:], false)
	}
	if len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF {
		return decodeUTF16(b[2:], true)
	}

	// 2) 带 BOM 的 UTF-8
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		return string(b[3:])
	}

	// 3) 无 BOM：按 0x00 分布判断是否 UTF-16LE
	limit := len(b)
	if limit > 200 {
		limit = 200
	}
	zeros := 0
	for i := 0; i < limit; i++ {
		if b[i] == 0 {
			zeros++
		}
	}
	if limit >= 4 && zeros*100/limit > 25 {
		return decodeUTF16(b, false)
	}

	// 4) 兜底：合法 UTF-8 直接返回
	if utf8.Valid(b) {
		return string(b)
	}
	return string(b)
}

// decodeUTF16 把 UTF-16 字节流转为 UTF-8 字符串
func decodeUTF16(b []byte, bigEndian bool) string {
	n := len(b) / 2
	u16 := make([]uint16, 0, n)
	for i := 0; i < n; i++ {
		if bigEndian {
			u16 = append(u16, uint16(b[2*i])<<8|uint16(b[2*i+1]))
		} else {
			u16 = append(u16, uint16(b[2*i])|uint16(b[2*i+1])<<8)
		}
	}
	return string(utf16.Decode(u16))
}

// runExternal 执行外部命令；dryRun 时只打印
func runExternal(dryRun bool, name string, args ...string) {
	fmt.Printf("$ %s %s\n", name, strings.Join(args, " "))
	if dryRun {
		fmt.Println("  (dry-run，未执行)")
		return
	}
	c := exec.Command(name, args...)
	// 新版 wsl.exe 支持 WSL_UTF8=1，强制 UTF-8；老版本忽略此变量，走启发式解码
	c.Env = append(os.Environ(), "WSL_UTF8=1")
	out, err := c.CombinedOutput()
	if len(out) > 0 {
		fmt.Print(decodeOutput(out))
	}
	if err != nil {
		fmt.Printf("执行失败: %v\n", err)
	}
}

// runWSLNatConfig 写入 %USERPROFILE%\.wslconfig 设置 NAT 网络
func runWSLNatConfig(dryRun bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Printf("获取用户目录失败: %v\n", err)
		return
	}
	path := filepath.Join(home, ".wslconfig")
	content := "[wsl2]\nnetworkingMode=nat\nvmSwitch=Default Switch\n"

	fmt.Printf("目标文件: %s\n", path)
	fmt.Println("写入内容:")
	fmt.Print(content)
	if dryRun {
		fmt.Println("(dry-run，未写入)")
		return
	}

	// 不存在则创建（对齐原 PowerShell 片段语义）
	if _, err := os.Stat(path); err != nil {
		if _, err := os.Create(path); err != nil {
			fmt.Printf("创建 .wslconfig 失败: %v\n", err)
			return
		}
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		fmt.Printf("写入 .wslconfig 失败: %v\n", err)
		return
	}
	fmt.Println("已写入 .wslconfig")
	fmt.Println("提示: 可执行 wsl --shutdown 后重启 WSL 使配置生效")
}