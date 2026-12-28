# AriaGo

[![Listed on Awesome MyGo](https://awesomemygo.dev/badge.svg)](https://awesomemygo.dev/apps/ariago)

一个清新、原生、专注本机的 aria2 下载管理器。用 Go 和
[mygo](https://mygo.run/zh) 的原生 UI 写成。

![AriaGo](docs/screenshot.png)

> 本项目由 DeepSeek V4.1 Flash 1017 & 1214 实现

## 功能

- 自动检测本机 aria2c：优先连接已运行的 RPC，没有时自动启动并管理一个
  aria2c 子进程
- HTTP / HTTPS / FTP / SFTP 下载
- 多 URL、镜像合并、Metalink 导入、拖放文件、剪贴板粘贴
- 暂停 / 继续 / 移除 / 重试、全部暂停 / 全部开始、队列上移下移
- 失败任务重试会替换旧条目并续传；已完成任务可“重新下载（保留原任务）”，生成副本
- 右键下载中 / 等待中 / 已暂停的任务可修改目录、文件名、连接数、限速、代理、认证等参数并续传；排队任务保留原队列位置
- 移除任务时可选择同时删除文件和 `.aria2` 控制文件
- 任务筛选、搜索、排序、多选、右键菜单
- 详情面板：大进度、速度、剩余时间、保存路径、带坐标单位的速度曲线、
  分段分布、文件列表、错误诊断；完成后显示平均速度和完成时间
- 下载完成后校验 SHA-256 / SHA-512 / MD5 / SHA-1：粘贴校验值，与本地文件
  计算结果对比
- 系统任务栏进度
- 设置：下载目录、并发、连接数、每服务器连接数、分段大小、限速、代理、
  User-Agent、主题、通知、关闭到托盘、开机自启、历史记录保留数量，以及
  aria2c 与 aria2.conf 路径；保存时显示是否已应用到 aria2
- 托盘、菜单栏、系统通知、单实例、`.metalink` 文件关联
- 浅色 / 深色主题，默认浅色；浅色是清新薄荷主题
- Linux 下直接运行构建产物时，首次启动会写入用户级桌面条目和图标，
  让 Wayland/KDE 的标题栏和任务栏显示 AriaGo 图标；安装 .deb/.rpm 或 Arch
  软件包后使用系统条目
- 历史记录跨重启保留

## 支持平台

| 平台 | 架构 | 状态 |
|---|---|---|
| Linux | amd64 / arm64 | 正式支持；主要开发和测试平台 |
| Windows | amd64 / arm64 | 提供安装包和便携版，建议安装后自行验证 |
| macOS | arm64 / amd64 | 实验性；未签名，不推荐普通用户安装 |

## 安装

AriaGo 只是一个管理界面，实际的下载由本机已安装的
[aria2](https://github.com/aria2/aria2)（`aria2c`）完成，所以每个平台都需要先安装它。

### Linux

从 Release 下载：

- Debian / Ubuntu：安装 `.deb`；
- Fedora 等：安装 `.rpm`；
- 其他发行版：解压 `.tar.gz`，运行其中的 `install.sh`，安装到 `~/.local`。

需要 aria2c（用发行版的包管理器安装即可，例如 apt / dnf / pacman）和
GTK 4.14 或更高版本（Debian / Ubuntu 的 `libgtk-4-1`，Fedora / Arch 的
`gtk4`）。

托盘图标通过 D-Bus 的 StatusNotifierItem 提供，不需要额外运行库；桌面面板需要
支持该协议。KDE Plasma、Ubuntu 等默认支持，GNOME 需要安装 AppIndicator 扩展。

### Windows

- 安装版：`ariago-setup-<版本>-<架构>.exe`；
- 便携版：`ariago-<版本>-windows-<架构>.exe`；
- 安装 aria2，确保 `aria2c.exe` 在 `PATH` 中，或在“设置 → 连接”里填写绝对路径。

### macOS

- 提供 `arm64` 和 `amd64` 两个 DMG；
- 用 Homebrew 安装 aria2：`brew install aria2`；
- **构建包使用 ad-hoc 签名，没有经过 Apple Developer ID 签名或公证，系统可能阻止打开；仅建议自行构建和测试使用。**

## 关于文件大小

`文件预分配 = 不预分配` 不会预先占用磁盘空间，但多连接下载需要随机写入，
aria2 仍会把文件截断到最终长度，所以 `ls -l` 会显示完整大小；实际占用用
`du -h` 查看。移除任务时默认保留文件和 `.aria2` 控制文件（用于断点续传），
可以在移除确认框里勾选一并删除。

## 代理与认证

- 全局代理在“设置 → 网络”，对之后新建的任务生效；
- 新建或“修改参数并续传”时，高级选项里的代理只作用于该任务，优先于全局值；
- 代理用户名/密码属于代理服务器；HTTP / FTP 用户名/密码属于下载服务器，两者独立；
- aria2 默认的 `no-proxy` 包含 `127.0.0.1`、`localhost`、`::1`，用本机地址测试时不会走代理；
- 修改代理后，已经在下载的任务仍使用旧连接，需要右键“修改参数并续传…”或重新添加才会应用。

## 不支持

- BT、Magnet、`.torrent`、做种
- 跨机器远程 RPC（只连接本机 `127.0.0.1`）
- 账号和登录

## 开发环境

- Go 1.27 或更高
- Linux 构建和运行需要 GTK 4.14 或更高版本
- 托盘需要支持 StatusNotifierItem 的桌面面板，不需要 `libayatana-appindicator`
- aria2 的安装见“安装”一节

## 开发与运行

如果 `proxy.golang.org` 超时，可以在命令前加上
`GOPROXY=https://goproxy.cn,direct`。

mygo CLI 已由 `go.mod` 的 `tool` 声明固定，下面的命令通过 `go tool mygo`
调用，版本会跟随项目。

```bash
# 开发模式，修改 Go 文件后自动重启
go tool mygo dev

# 或者直接运行
go run .

# 测试
go test ./...
go tool mygo vet .

# 用真实 aria2c 跑一次端到端下载测试
ARIA2_INTEGRATION=1 go test ./internal/aria2 -run TestDaemonIntegration -v
```

## 构建

```bash
go tool mygo build
```

Linux 上会生成可执行文件、`.deb`、`.rpm`、带 `install.sh` 的归档以及 Arch 的
`PKGBUILD`，位于 `build/`。`go tool mygo build -platform darwin/universal,windows/amd64,linux/amd64`
可以交叉编译。

## 数据与配置

| 平台 | 配置 / 会话 / 历史 | 日志 |
|---|---|---|
| Linux | `$XDG_CONFIG_HOME/AriaGo`，没有则 `~/.config/AriaGo` | `<数据目录>/logs/aria2.log` |
| macOS | `~/Library/Application Support/AriaGo` | `~/Library/Logs/AriaGo` |
| Windows | `%AppData%\AriaGo` | `<数据目录>\logs\aria2.log` |

例如，Linux下
- 配置：`~/.config/AriaGo/config.json`（权限 0600，包含 RPC secret）
- 会话：`~/.config/AriaGo/aria2.session`
- 历史：`~/.config/AriaGo/history.json`
- 日志：`~/.config/AriaGo/logs/aria2.log`

RPC 只监听 `127.0.0.1`，默认端口 `6800`。如果本机已经有一个 aria2 在运行，
AriaGo 会优先连接它；secret 不匹配时可以在“设置 → 连接”里填写正确的
secret，或让 AriaGo 使用另一个端口。

启动受管 aria2 时，AriaGo 默认读取 `~/.aria2/aria2.conf`，也可以在“设置 → 连接”
中指定其他 `aria2.conf` 路径；AriaGo 会把本次的 RPC secret 合并到临时配置中，
避免 secret 出现在进程命令行里，并在启动完成后删除临时配置。

## 结构

```
main.go                    窗口、菜单、托盘、单实例
internal/aria2/            JSON-RPC 客户端、类型、aria2c 进程管理
internal/app/              应用状态、轮询、任务操作、界面、设置
resources/                 应用图标与托盘图标
docs/screenshot.png        界面效果图
```

## 说明

- 渲染层只使用 mygo 的 `ui` 包；视图在窗口打开时构建一次，之后由信号驱动
  局部更新，后台轮询通过 `Window.Update` 回到主线程更新状态。
- 分段分布优先读取 aria2 的 `bitfield`；HTTP 任务没有 bitfield 时按完成比例
  近似绘制。
- 性能上只构建列表视口内的行；历史记录默认保留 500 条，可在设置里调整到 50–5000 条。
