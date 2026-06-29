# Exo Topology Demo Deployment Guide

这份文档基于一次真实安装过程整理，重点不是“最理想的部署方式”，而是“最少踩坑地把它跑起来”。

适用目标：

- 中心服务部署在 Ubuntu / Debian Linux
- 计算节点运行 Ubuntu / Debian Linux
- 页面通过内网或公网 IP 访问
- 这是 demo，不是生产级部署

## 1. 先说最重要的结论

- 中心服务如果用 `--demo-nodes 4` 启动，页面一定会出现假数据节点
- 如果你要只看真实节点，中心必须用 `--demo-nodes 0`
- `join.sh` 适合有 `systemd` 的真实 Linux 主机
- 某些容器、DSW、Notebook、无 `systemd` 环境不适合直接 `curl | bash`

## 2. 目录内容确认

在服务器构建前，先确认仓库内容完整。正确目录至少要有：

```text
README.md
cmd/
go.mod
internal/
scripts/
web/
docs/
```

如果你进入项目后只有 `docs/`，说明拉到的不是完整代码，不能继续构建。

## 3. 构建依赖

构建需要：

- Go 1.24+
- Node.js 20+
- pnpm

### 3.1 Node / pnpm

如果 `pnpm: command not found`，先安装 Node 和 pnpm。

如果 `npm install -g pnpm` 因权限失败，可优先使用：

```bash
corepack enable
corepack prepare pnpm@latest --activate
pnpm -v
```

如果 `npm registry` 配错，可能出现 `pnpm` 404。此时先修 registry：

```bash
npm config set registry https://registry.npmmirror.com/
```

然后再安装或激活 pnpm。

### 3.2 pnpm approve-builds

首次安装前端依赖时，可能出现：

```text
[ERR_PNPM_IGNORED_BUILDS] Ignored build scripts: esbuild
```

这时执行：

```bash
cd ~/exo-topology-demo/web
pnpm approve-builds
```

在交互界面中批准 `esbuild`，然后回项目根目录继续构建。

### 3.3 Go 1.24

如果系统里已经有 `go`，但版本不足，构建时可能出现：

```text
go: downloading go1.24.4 (linux/amd64)
... proxy.golang.org ... i/o timeout
```

这是自动下载 Go 1.24 工具链失败。

推荐方案是直接手工安装 Go 1.24.4，然后关闭自动工具链下载。

#### amd64

```bash
cd /tmp
curl -L -o go1.24.4.linux-amd64.tar.gz https://golang.google.cn/dl/go1.24.4.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.24.4.linux-amd64.tar.gz
echo 'export PATH=/usr/local/go/bin:$PATH' >> ~/.bashrc
source ~/.bashrc
go version
go env -w GOTOOLCHAIN=local
```

#### arm64

把包名改为：

```text
go1.24.4.linux-arm64.tar.gz
```

## 4. Windows 换行问题

如果脚本报这个错误：

```text
/usr/bin/env: ‘bash\r’: No such file or directory
```

说明 `.sh` 文件被 Windows `CRLF` 换行污染了。

修复：

```bash
find . -type f -name '*.sh' -exec sed -i 's/\r$//' {} +
chmod +x scripts/*.sh
```

如果当前目录权限不对，可以先复制到你自己可写的目录再修。

## 5. 开始构建

在项目根目录执行：

```bash
./scripts/build-release.sh
```

成功后会看到类似：

```text
Release artifacts written to /home/<user>/exo-topology-demo/dist
```

## 6. 启动中心服务

### 6.1 演示模式

如果你只是要看 demo 效果：

```bash
./dist/demo-server --host <server-ip> --port 43127 --demo-nodes 4
```

这会显示四个模拟节点：

- `compute-01`
- `compute-02`
- `compute-03`
- `compute-04`

### 6.2 真实节点模式

如果你要页面只显示真实加入节点：

```bash
./dist/demo-server --host <server-ip> --port 43127 --demo-nodes 0
```

这是推荐的实际演示启动方式。

### 6.3 启动后的输出

中心启动后会打印：

```text
Dashboard: http://<server-ip>:43127
Join: curl -fsSL http://<server-ip>:43127/join.sh | sudo bash
```

## 7. 防火墙与访问

确保中心机器放行端口，例如 `43127/tcp`。

`ufw` 示例：

```bash
sudo ufw allow 43127/tcp
```

## 8. 计算节点加入方式

### 8.1 有 systemd 的正常 Linux 主机

在计算节点上执行：

```bash
curl -fsSL http://<server-ip>:43127/join.sh | sudo bash
```

安装成功后通常会看到：

```text
Created symlink /etc/systemd/system/multi-user.target.wants/exo-demo-agent.service → /etc/systemd/system/exo-demo-agent.service.
```

这表示：

- agent 下载成功
- 二进制安装成功
- systemd 服务创建成功
- `enable` 成功

然后检查状态：

```bash
sudo systemctl status exo-demo-agent --no-pager
sudo journalctl -u exo-demo-agent -f
```

### 8.2 无 systemd 的环境

某些环境不适合 `join.sh`，例如：

- DSW / Notebook 容器
- 某些 CI 容器
- PID 1 不是 `systemd` 的运行环境

这时不要直接依赖 `curl | bash` 安装服务，而是手工下载 agent 并前台运行。

#### amd64

```bash
curl -fsSL http://<server-ip>:43127/downloads/agent-linux-amd64 -o ./exo-demo-agent
chmod +x ./exo-demo-agent
./exo-demo-agent --server http://<server-ip>:43127
```

#### arm64

```bash
curl -fsSL http://<server-ip>:43127/downloads/agent-linux-arm64 -o ./exo-demo-agent
chmod +x ./exo-demo-agent
./exo-demo-agent --server http://<server-ip>:43127
```

你可以先这样判断是不是 systemd 环境：

```bash
ps -p 1 -o comm=
```

如果结果不是 `systemd`，优先走手工启动 agent。

## 9. GPU 采集说明

当前 agent 支持：

- NVIDIA：优先 `nvidia-smi`
- AMD：优先 `rocm-smi`
- 回退：`lspci`

所以：

- 没装 GPU 驱动或工具，节点仍能加入
- 只是 GPU 利用率、温度、显存信息可能不完整

## 10. 常见问题排查

### 10.1 页面里全是假节点

原因：中心服务用的是：

```bash
--demo-nodes 4
```

处理：改成：

```bash
--demo-nodes 0
```

### 10.2 `join.sh` 卡住或不生效

优先检查：

```bash
curl -fsSL http://<server-ip>:43127/join.sh | sed -n '1,80p'
ps -p 1 -o comm=
```

如果不是 `systemd` 环境，改用手工下载 agent。

### 10.3 `pnpm` 不存在

处理：

```bash
corepack enable
corepack prepare pnpm@latest --activate
pnpm -v
```

### 10.4 `pnpm` 安装失败并提示权限不足

原因：当前用户无法写全局 npm 目录。  
处理：优先用 `corepack`，不要强依赖全局 `npm install -g pnpm`。

### 10.5 `.sh` 不能执行

可能原因：

- `CRLF`
- 文件不可执行
- 当前目录权限不对

处理：

```bash
find . -type f -name '*.sh' -exec sed -i 's/\r$//' {} +
chmod +x scripts/*.sh
```

### 10.6 Go 工具链下载超时

原因：`proxy.golang.org` 不通。  
处理：直接装 Go 1.24.4，并执行：

```bash
go env -w GOTOOLCHAIN=local
```

## 11. 推荐的最终演示流程

### 中心机器

```bash
./dist/demo-server --host <server-ip> --port 43127 --demo-nodes 0
```

### 真实计算节点

有 systemd：

```bash
curl -fsSL http://<server-ip>:43127/join.sh | sudo bash
```

无 systemd：

```bash
./exo-demo-agent --server http://<server-ip>:43127
```

## 12. 生产提醒

这个项目是 demo，不要把它当生产架构直接上公网。当前没有：

- 登录
- 鉴权
- TLS
- 持久化

更适合：

- 内网演示
- 小规模 PoC
- 临时验证拓扑可视化和节点发现流程

