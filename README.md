# helper-tools

一个可扩展的命令行工具集合。工具以命令为单位组织功能，适合将日常操作集中到一个可执行文件中，并支持后续继续增加新的操作类型。

项目使用 Go 1.27.3 构建，仅依赖 Go 标准库。

## 构建

```powershell
go test ./...
go build -trimpath -ldflags="-s -w" -o h.exe .
```

使用 `make install` 会按 `GOBIN` 或 `GOPATH/bin` 安装为 `h.exe`。将该目录加入 PATH 后，可以直接输入 `h` 或 `h.exe`。

## 安装 Release 版本

Release 页面提供 Linux、macOS 和 Windows 的压缩包，并提供 `SHA256SUMS` 校验文件。也可以使用自动安装脚本。

Linux 或 macOS：

```bash
curl -fsSL https://raw.githubusercontent.com/alex-my/helper-tools/master/scripts/install.sh | sh
```

默认安装到 `~/.local/bin/h`。如果该目录不在 PATH 中，请按脚本提示加入 PATH。也可以指定安装目录或版本：

```bash
curl -fsSL https://raw.githubusercontent.com/alex-my/helper-tools/master/scripts/install.sh -o install.sh
HELPER_TOOLS_INSTALL_DIR="$HOME/bin" HELPER_TOOLS_VERSION=v1.0.0 sh install.sh
```

Windows PowerShell：

```powershell
irm https://raw.githubusercontent.com/alex-my/helper-tools/master/scripts/install.ps1 | iex
```

Windows 默认安装到 `%LOCALAPPDATA%\helper-tools\bin\h.exe`，脚本会将该目录加入当前用户的 PATH。安装完成后请打开新的终端，然后执行：

```powershell
h.exe
# 或
h
```

如果希望先检查脚本内容，可以先下载 `install.sh` 或 `install.ps1` 后再执行。也可以直接从 GitHub Release 页面手动下载对应系统和架构的压缩包。自动安装脚本会校验 `SHA256SUMS`，校验失败时不会安装文件。

## 使用

直接运行 `h.exe` 会打开交互菜单。也可以通过命令行参数直接执行命令。

```text
h.exe                 # 打开交互菜单
h.exe --help          # 查看命令帮助
h.exe --version       # 查看版本号
h.exe pwd             # 执行 pwd 命令
```

当前已提供的操作包括当前路径查看、批量项目处理和远程地址设置。后续功能可以继续作为独立命令接入，不需要改变现有的交互入口。

程序会在当前目录下按命令需要查找目标目录，默认最多向下扫描 6 层。批量操作会显示单行进度条，包含已完成数量、成功数、失败数、耗时和当前目标。外部程序通过操作系统接口直接启动，不经过 shell 解析。每个目标的输出和错误都会显示，命令失败时会返回非零状态。

## 开发

```powershell
go test -race ./...
go vet ./...
go build -trimpath -ldflags="-s -w" -o h.exe .
```
