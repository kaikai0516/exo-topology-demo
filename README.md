# Exo Topology Demo

一个受 [exo](https://github.com/exo-explore/exo) 启发的轻量服务器拓扑 Demo。中心服务自动选择局域网 IP 和空闲端口；算力服务器执行一条 curl 命令后，会持续上报 Linux、CPU、内存、磁盘及 NVIDIA/AMD GPU 信息。

> 仅用于隔离、可信的演示网络。项目没有登录、鉴权或 TLS，请勿直接暴露到公网或不可信办公网。

## 能力

- 自动选择中心服务的 LAN IP 与空闲 TCP 端口
- Svelte 5 + D3 的 exo 风格动态拓扑
- SSE 实时刷新节点与在线状态
- 一条 curl 命令安装 systemd Agent
- NVIDIA `nvidia-smi`、AMD `rocm-smi` 和 `lspci` 回退检测
- Linux `amd64`、`arm64` Agent
- 内置模拟节点模式，无需第二台机器即可演示

## 构建

需要 Go 1.24+、Node.js 20+ 和 pnpm。

Linux/macOS：

```bash
./scripts/build-release.sh
```

Windows PowerShell：

```powershell
./scripts/build-release.ps1
```

构建产物位于 `dist/`。

## 启动中心服务

```bash
./dist/demo-server --demo-nodes 5
```

不指定 `--host` 和 `--port` 时，服务会自动选择可访问的局域网 IPv4，并让操作系统分配空闲端口：

```text
Dashboard: http://10.0.0.8:43127
Join: curl -fsSL http://10.0.0.8:43127/join.sh | sudo bash
```

可覆盖自动选择：

```bash
./dist/demo-server --host 192.168.1.20 --port 8080
```

`--demo-nodes 0` 关闭模拟节点。

## 加入算力服务器

在 Ubuntu/Debian 算力服务器执行中心页面给出的命令：

```bash
curl -fsSL http://10.0.0.8:43127/join.sh | sudo bash
```

安装器会根据 `uname -m` 下载 `amd64` 或 `arm64` Agent，并创建 `exo-demo-agent.service`。Agent 每 5 秒发送一次心跳；超过 15 秒未上报的节点会显示为离线。

查看日志：

```bash
sudo journalctl -u exo-demo-agent -f
```

卸载：

```bash
sudo systemctl disable --now exo-demo-agent
sudo rm -f /etc/systemd/system/exo-demo-agent.service
sudo rm -f /usr/local/bin/exo-demo-agent
sudo systemctl daemon-reload
```

## GPU 检测

- NVIDIA：优先使用 `nvidia-smi`
- AMD：优先使用 `rocm-smi`
- 回退：使用 `lspci` 识别 GPU 型号

缺少工具或驱动不会阻止节点加入，无法获取的利用率、温度或显存显示为 `N/A`。

## API

- `GET /healthz`
- `GET /api/topology`
- `GET /api/events`
- `POST /api/heartbeat`
- `GET /join.sh`
- `GET /downloads/agent-linux-amd64`
- `GET /downloads/agent-linux-arm64`

所有状态仅保存在中心进程内存中；中心重启后，在线 Agent 会自动重新注册。
