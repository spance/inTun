# inTun

[English](README.md) | [简体中文](README_CN.md)

Interactive SSH Tunnel - 跨平台 SSH 隧道管理器，基于纯 Go 实现，提供现代化 TUI 界面。

[![Go Version](https://img.shields.io/badge/go-1.26.12%2B-blue)](https://go.dev)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)

## 界面预览

![V2 隧道状态、SFTP 传输与映射向导，使用示例数据](docs/assets/intun-preview.webp)

## 功能特性

- **TCP 与 UDP 转发**：本地与远程 TCP/UDP 转发，以及动态 SOCKS5 TCP 代理 (-D)
- **纯 Go SSH 实现**：不依赖系统 ssh/plink，完全跨平台
- **实时监控**：上下行流量统计 (TX/RX)、传输速率、网络延迟
- **OpenSSH 配置解析**：支持别名、通配符、`Include`、多个密钥、`IdentityAgent`、`IdentitiesOnly` 和 `ProxyJump`
- **主机发现**：可按别名、地址、用户和 `#!! GroupLabels` 搜索；没有配置文件时也可直接输入 `user@host:port`
- **交互式主机密钥验证**：首次连接时确认主机密钥指纹。保存前再次核对 `known_hosts`，遇到密钥冲突时拒绝连接。
- **完整认证流程**：支持 SSH agent、未加密/加密私钥、密码和 keyboard-interactive
- **连接健康检测**：SSH/TCP 双重保活，断线显示错误原因，按 `r` 手动重连
- **远程隧道 LAN 目标**：本地目标和远程监听均支持 `ip:port` 格式
- **安全 SFTP 管理器**：响应式本地/远程浏览、原子覆盖、单次目录扫描计划、跳过非普通文件、取消操作和所有方向的覆盖确认
- **键盘驱动界面**：快捷键操作，高效导航

## 安装

### 从源码构建

```bash
git clone https://github.com/spance/intun.git
cd intun
```

**Windows（PowerShell）**：使用 Windows 版 Go，只构建 `bin\intun.exe`，无需 Make 或 WSL。

```powershell
.\scripts\build.ps1
.\bin\intun.exe
```

**macOS / Linux**：

```bash
make build

# 或交叉编译所有平台
make all
```

### 系统安装（macOS / Linux）

```bash
make install    # 构建并复制到 /usr/local/bin/
```

### 预编译二进制

从[最新稳定版](https://github.com/spance/intun/releases/latest)选择与系统和处理器匹配的程序，安装前对照 `checksums-sha256.txt` 核对 SHA-256。运行 `intun --version` 或在隧道列表按 `?` 可查看完整版本号。[查看 V2 更新内容](CHANGELOG.md)。

**从 V1 升级？** 保留原程序，退出后备份已有的隧道历史。TCP 和 SFTP 不需要在服务端安装 inTun；使用 UDP 时，需将匹配的程序放到远端账号非交互会话的 `PATH` 中。详见[升级、部署与回退](docs/upgrade.md)。

## 快速开始

启动 intun：

```bash
./bin/intun
```

### 创建隧道

1. 按 `c` 创建新隧道
2. 从 `~/.ssh/config` 中选择或搜索主机，也可按 `m` 直接输入 `user@host:port`
3. 选择隧道类型：
   - **本地 TCP**：将本地 TCP 端口转发至远程服务
   - **本地 UDP**：通过 SSH 将本地 UDP 数据报中继至远程 UDP 服务
   - **远程 TCP**：将远程 TCP 端口转发至本地服务（支持 LAN 目标地址）
   - **远程 UDP**：开放远端 UDP 端口，并将数据报中继至本地 UDP 服务
   - **动态 TCP**：创建 SOCKS5 TCP 代理
4. 确认或修改监听地址与目标地址（动态 TCP 只需一个端口）。

隧道进入 **Running** 后，inTun 会按 SSH 主机配置和隧道类型保存最近成功的地址。再次选择该主机时，默认选中最近成功的类型，并预填该类型的地址。按 `Enter` 沿用当前值，按 `Ctrl+U` 清空后可重新输入。远程 UDP 绑定非回环地址时仍需确认。

这些默认值在重启后保留，存放在系统用户配置目录下的 `intun/tunnel-history` 中。退出 inTun 后删除该目录即可清空历史默认值。

### 协议模型

每条隧道只包含一个方向和一种协议。TCP 与 UDP 隧道彼此独立，可以同时运行；由于操作系统分别维护 TCP 和 UDP 端口空间，两条不同协议的隧道也可以使用相同的数字端口。

| 隧道类型 | 监听端 / 客户端侧 | 目标端 |
|----------|-------------------|--------|
| 本地 TCP | 本机 TCP 监听端口 | 远端 TCP 服务 |
| 本地 UDP | 本机 UDP 客户端 | 远端 UDP 服务 |
| 远程 TCP | 远端 TCP 监听端口 | 本机 TCP 服务 |
| 远程 UDP | 远端 UDP 客户端 | 本机 UDP 服务 |
| 动态 TCP | 本机 SOCKS5 监听端口 | 远端可达的 TCP 目标 |

UDP 转发使用带长度边界的数据报协议封装在 SSH session 中，远端主机的 `PATH` 中必须安装兼容版本的 `intun`。该模式保留 UDP 数据报边界，但 SSH 底层仍为 TCP，会受到队头阻塞影响；适合 DNS、监控和控制流量，不适合对延迟敏感的音视频、游戏或 QUIC。

远程 UDP 仅输入端口时默认绑定 `127.0.0.1`。显式填写 `0.0.0.0:5353` 等非回环地址会按照远端账户权限和主机防火墙对 LAN 或公网暴露。UDP listener 由远端 `intun` 进程直接创建，因此不受 OpenSSH `GatewayPorts` 和 `AllowTcpForwarding` 控制。

远程 UDP 是有状态中继：每个远端来源使用独立的本地 UDP socket，但本地目标看到的是 inTun 的本地源地址，而不是原始远端客户端地址。当前不支持广播和组播转发。

### 快捷键

浏览时按 `?` 查看当前界面可用的操作，按 `Esc` 关闭帮助。窗口较矮时，可用方向键或 `PgUp` / `PgDn` 滚动查看长弹窗，确认按键始终可见。

主界面：

| 按键 | 操作 |
|------|------|
| `c` | 创建隧道 |
| `r` | 重新连接 |
| `s` | 停止/启动 |
| `d` | 删除隧道 |
| `f` | 为运行中的隧道打开 SFTP 文件管理器 |
| `Tab` | 在详情和紧凑列表之间切换，保留当前选中隧道 |
| `↑↓` / `PgUp` / `PgDn` / `Home` / `End` | 逐条选择、翻页或跳到首尾 |
| `q` / `e` | 退出 |

主机选择界面：

| 按键 | 操作 |
|------|------|
| `/` | 按别名、主机、用户或标签过滤 |
| `m` | 手动输入 SSH 主机 |
| `↑↓` / `PgUp` / `PgDn` | 导航匹配项 |
| `Enter` | 选择 |

SFTP 界面：

| 按键 | 操作 |
|------|------|
| `Tab` | 切换本地/远程面板 |
| `↑↓` / `PgUp` / `PgDn` / `Home` / `End` | 浏览文件列表或滚动预览内容 |
| `Enter` | 进入目录或返回父目录 |
| `Backspace` | 返回上级，并选中刚离开的目录 |
| `Ctrl+R` | 刷新文件列表，按名称保留选中项 |
| `s` | 按当前激活面板方向同步选中文件 |
| `r` | 二次确认后递归同步选中目录 |
| `n` | 重命名选中项，支持 `Ctrl+U` 清空名称和粘贴 |
| `v` | 预览普通文件的前 4 KiB，不读取软链接和特殊文件 |
| `q` / `Esc` | 关闭预览或退出 SFTP |
| `Enter` / `Esc` | 确认传输结果通知 |

从 **Local** 面板发起同步是上传，从 **Remote** 面板发起同步是下载。目录同步和文件覆盖都需要确认。若出现新的同名目标，或检测到计划内文件发生变化，单文件传输会停止，目录同步则跳过该项。请检查相关路径后重新发起同步。详见[文件校验与限制](docs/design/sftp-transfer.md)。

目录同步跳过软链接、特殊文件以及无法访问的条目，并在结果中列出跳过情况。取消操作或连接中断会停止传输。已经写入完成的文件会保留，未复制完成的文件不会替换目标。

在 POSIX 文件系统上，覆盖会保留目标文件原有的读、写和执行权限。新文件仅在源文件和目标端默认权限都允许时，才向同组或其他用户开放读取权限。若服务器无法设置所需权限，该文件的传输会停止，原文件不变。

## 系统要求

- 从源码构建需要 Go 1.26.12 或更新版本
- SSH agent、SSH 私钥或密码认证
- SSH 配置文件：`~/.ssh/config`（可选，用于主机发现）
- 远端 SSH 服务启用 SFTP 子系统（仅使用 SFTP 管理器时需要）
- 远端 `PATH` 中存在兼容版本的 `intun`（使用 UDP 转发时需要）

## 配置

intun 自动读取 `~/.ssh/config`：

```ssh
Host myserver
    Hostname example.com
    User user
    Port 2222
    IdentityFile ~/.ssh/custom_key
    #!! GroupLabels production web
```

支持字段：
- `Host` - 别名
- `Hostname` - 实际主机地址
- `User` - 用户名
- `Port` - 端口（默认 22）
- `IdentityFile` - 私钥路径
- `IdentityAgent` / `IdentitiesOnly` - SSH agent 与身份选择策略
- `ProxyJump` - 一个或多个逗号分隔的跳板主机
- `Include` 与通配符 `Host` 默认配置
- `#!! GroupLabels` - 标签（以金色高亮显示）

## 技术架构

- **UI 框架**: Bubble Tea v2 与 Bubbles v2 状态组件
- **SSH 库**: [golang.org/x/crypto/ssh](https://pkg.go.dev/golang.org/x/crypto/ssh)
- **SFTP 库**: [github.com/pkg/sftp](https://github.com/pkg/sftp)
- **样式渲染**: Lip Gloss v2，自适应宽屏/紧凑布局
- **转发模型**: 每条隧道持有一个方向/协议规格，再分派给相互独立的 TCP 或 UDP 实现
- **UDP 中继**: 通过 SSH session 传输带版本和长度边界的 UDP 帧，支持客户端 association 映射与空闲回收
- **UDP 角色**: `PeerRelay` 负责监听端口和客户端 association，`TargetRelay` 为每个 association 管理独立的目标 socket；本地与远程模式会交换两种角色所在的位置
- **统计监控**: 每秒采样速率。断线时结算最后一段流量，重连后继续累计 TX/RX 总量。
- **SSH 探活**: 连接建立时测一次 RTT，之后每 30 秒巡检。本端发送数据后持续收不到 SSH 数据时，会[提前检查链路](docs/troubleshooting.md#silent-network-loss)。
- **TUI 架构**: 领域状态分组、类型化异步命令、过期结果 ID、隧道列表可见行渲染和需确认的结果弹窗
- **SFTP 安全性**: 临时文件原子替换、按目标路径授权覆盖、禁止覆盖式重命名、会话内不可变同步计划和基于 context 的取消

## 开发

[版本路线图](docs/roadmap.md) · [架构设计](docs/architecture.md) · [开发指南](docs/development.md) · [测试指南](docs/testing.md) · [自动化验收](docs/acceptance.md) · [故障排查](docs/troubleshooting.md)

[贡献指南](CONTRIBUTING.md) · [更新记录](CHANGELOG.md) · [安全问题反馈](SECURITY.md)

```bash
# 本地构建
make build

# 运行测试
make test

# 可选：本机 OpenSSH 往返测试（macOS/Linux 普通用户，PATH 中需有 sshd 和 ssh-keygen）
go test -tags=openssh -run '^TestOpenSSH$' -count=1 ./internal/platform

# 代码检查：格式、Vet、Staticcheck、竞态测试、85% 覆盖率、漏洞与完整历史机密扫描
make check

# 通过伪终端操作实际可执行文件（macOS/Linux 普通用户，需 sshd）
make e2e-smoke
make e2e

# 发版门禁：代码检查、OpenSSH、终端、完整回归与连续启停
make acceptance

# 可选：混合负载耐久测试与性能测量
make endurance DURATION=30m
make perf

# 注入版本号
VERSION=$(git describe --tags)
go build -ldflags "-X main.Version=$VERSION" ./cmd/intun

# 交叉编译
make all    # 全平台编译
```

Windows 请在仓库根目录用 PowerShell 和 Windows 版 Go 运行[原生验收](docs/acceptance.md#native-windows)。脚本会执行单元测试，通过 ConPTY 操作真实的 `intun.exe`，验证 SSH agent 命名管道、文件锁和隧道连续启停等场景。无需 WSL 或系统 sshd。

```powershell
.\scripts\acceptance.ps1
```

### 发布检查

发布前需要运行测试，并扫描已跟踪文件中的敏感信息。凭据、私钥、token、本地文件系统路径、用户名、机器名、私有主机名和私有域名都应视为发布阻断项。文档和测试示例应使用 `example.com`、`/path/to/project`、`user` 等占位内容。

### 调试

设置 `INTUN_LOG` 启用诊断日志。日志权限固定为 `0600`，达到 5 MiB 时轮转并保留一份备份：

```bash
INTUN_LOG=/tmp/intun.log ./bin/intun
```

## 项目结构

```
cmd/intun/
  └── main.go              # 入口程序

internal/
  ├── config/              # SSH 配置解析 + GroupLabels
  ├── session/             # 连接契约、认证请求、转发规格和错误类型
  ├── platform/            # SSH 连接、主机密钥管理和 SFTP 驱动适配
  ├── testutil/            # 测试专用的模拟连接与执行器
  ├── tunnel/              # 隧道生命周期管理（线程安全）
  ├── logging/             # 可选诊断日志、轮转与限频
  ├── monitor/             # 统计监控（同步更新）
  ├── sftp/                # SFTP 读写、同步、预览、重命名
  ├── udprelay/            # UDP 帧协议、角色中继、association 生命周期
  └── tui/                 # 事件协调、隧道列表、向导、SFTP 面板、认证和共享组件
```

## 许可协议

MIT License - 详见 [LICENSE](LICENSE) 文件。
