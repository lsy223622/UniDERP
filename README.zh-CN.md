<div align="center">

# UniDERP

**在多个独立 Tailnet 之间共享自建 Tailscale DERP 中继 — 自带管理面板、按 Tailnet 公平限速、无需修改客户端。**

[![Release](https://img.shields.io/github/v/release/lsy223622/UniDERP?label=release)](https://github.com/lsy223622/UniDERP/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/lsy223622/UniDERP/ci.yml?branch=main&label=CI)](https://github.com/lsy223622/UniDERP/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.27.4-00ADD8?logo=go&logoColor=white)](go.mod)
[![Docker](https://img.shields.io/badge/Docker-linux%2Famd64%20%7C%20arm64-2496ED?logo=docker&logoColor=white)](Dockerfile)
[![License: GPL v3](https://img.shields.io/github/license/lsy223622/UniDERP)](LICENSE)

[English](README.md) · **简体中文**

[界面预览](#界面预览) · [功能特性](#功能特性) · [架构与模式](#架构与模式) · [快速开始](#快速开始) · [TLS 与反向代理](#tls-与反向代理) · [日常运维](#日常运维与-cli) · [源码构建](#从源码构建)

</div>

---

官方 `derper` 的节点校验机制一次只能绑定一个 Tailnet。如果你和朋友各自维护着几台自建 DERP 服务器，想把节点池化共享给多个独立的 Tailnet 使用，又不想合并网络、折腾客户端或交出主机控制权，UniDERP 就是为此设计的。

由一台**主控（Controller）**通过只读 OAuth 同步各 Tailnet 的设备公钥、管理共享授权，再通过 HTTPS 控制流把带有效期和 QoS 规则的策略下发给**成员节点（Member）**及本机内置中继。每个节点运行打了补丁的 `derper` 在本地执行准入校验与带宽调度。

## 界面预览

<p align="center">
  <a href="docs/screenshots/console-overview-zh.png">
    <img src="docs/screenshots/console-overview-zh.png" alt="UniDERP Web 管理控制台概览：展示 4 台已就绪 DERP 节点、3 个接入 Tailnet、跨账号授权与本机内置节点状态" width="100%">
  </a>
</p>
<p align="center">
  <sub><strong>集群概览</strong> — 实时呈现成员节点就绪状态、Tailnet 凭据健康度、跨账号使用授权与本机内置中继状态。</sub>
</p>

<table>
  <tr>
    <td width="50%" valign="top">
      <a href="docs/screenshots/tailnets-derpmap-zh.png">
        <img src="docs/screenshots/tailnets-derpmap-zh.png" alt="UniDERP 我的 Tailnet 视图：展示 homelab-prod、team-dev、edge-iot、DERP map JSON 导出与浏览器本地策略合并工具" width="100%">
      </a>
      <p align="center"><sub><strong>Tailnet 管理与 DERP map 导出</strong> — 只读 OAuth 同步、按 Tailnet 导出 <code>derpMap</code> 及浏览器本地 HuJSON 策略合并。</sub></p>
    </td>
    <td width="50%" valign="top">
      <a href="docs/screenshots/qos-bandwidth-zh.png">
        <img src="docs/screenshots/qos-bandwidth-zh.png" alt="UniDERP 按 Tailnet 带宽调度视图：展示 200 Mbps RX/TX 预算、80%/20% 自用与共享组比例条与硬上限" width="100%">
      </a>
      <p align="center"><sub><strong>按 Tailnet 公平限速（QoS）</strong> — RX/TX 独立调度器、自用/共享组权重划分、空闲借用与单 Tailnet 硬上限。</sub></p>
    </td>
  </tr>
</table>

<details>
<summary>更多界面截图（节点运行观测、深色主题与英文界面）</summary>

- [节点运行状态报告与 HTTPS DERP / UDP STUN 端点探测](docs/screenshots/node-runtime-zh.png)
- [英文深色主题概览（Dark Mode）](docs/screenshots/console-overview-dark.png)
- [英文浅色主题概览（Light Mode）](docs/screenshots/console-overview-en.png)

</details>

## 功能特性

- **零客户端改动** — 原版 Tailscale 客户端直接使用，走标准 DERP 协议和自定义 DERP map；WireGuard 端到端加密与 Tailnet ACL 策略完全保留在 Tailscale 侧。
- **三步走共享握手** — 自己的 Tailnet 使用自己的节点即选即用；跨账号共享需经过 *发起申请 → 节点提供者批准 → 申请方确认* 后才会放行设备。
- **只读 OAuth 设备同步** — 仅使用 `devices:core:read` 只读凭据，并使用 `controller.key` 在主控本地加密存储；中继节点无需加入任何 Tailnet。
- **按 Tailnet 公平限速（QoS）** — RX 与 TX 方向独立调度，默认总预算 `100 Mbps`、自用/共享组权重 `8:2`，空闲带宽可互相借用，共享组内按 Tailnet 权重分配，且支持成员节点本地独立总上限。
- **离线有限存活与在线秒级撤销** — 离线权限严格受多重绝对截止时间约束；在线撤销在 `derper` 应用新策略后立即断开既有连接。
- **内置双语管理面板** — 支持**简体中文** / **English**（自动识别语言并支持原位切换）、跟随系统/浅色/深色主题、精细化角色权限（主控管理员 / 节点提供者 / 成员 / 节点本机管理员）、实时速率观测与独立 DERP/STUN 探测。
- **浏览器本地策略合并工具** — 粘贴完整的 Tailscale JSON/HuJSON 策略即可在浏览器内存中自动合并 `derpMap`，完整保留注释、ACL 和 `null` 排除项，并自动处理 `900–999` 区域 ID 冲突。
- **三种运行模式随时切换** — 支持**单节点（Standalone）**、**主控（Controller）**与**成员节点（Member node）**，可在面板中安全切换并封存/恢复主控数据。

## 架构与模式

```mermaid
flowchart LR
    TS["Tailscale API\n(只读 OAuth)"] -->|同步设备公钥| CTRL
    ADMIN["Web 面板 / 管理入口\n(:3378 /manage/)"] --> CTRL["UniDERP 主控\n(SQLite + 加密凭据)"]
    CTRL -->|HTTPS 控制流\n/cluster/v1/| NODE["成员节点 / 内置节点\n(本地策略缓存 + Watermark)"]
    NODE -->|受保护本地 IPC| DERP["Patched derper\n(:3377 DERP / :3478 STUN)"]
    CLIENTS["原版 Tailscale 客户端"] <-->|DERP + STUN| DERP
```

| 运行模式 | 角色定位 | 远程节点与跨账号共享 | 适用场景 |
| --- | --- | --- | --- |
| **单节点（Standalone）** | 主控 + 自动就绪的本机内置中继 | 禁用（所有者新建 Tailnet 时自动授予本机权限） | 单台服务器同时服务自己名下的多个独立 Tailnet |
| **主控（Controller）** | 集群控制面 + 可选本机内置中继 | 完整支持远程节点注册与三步共享授权 | 多人或团队共建、统一管理多台 DERP 节点 |
| **成员节点（Member node）** | 纯中继节点，接入已有主控 | 接入单个主控；保留独立的本机管理员与本地总限速 | 贡献一台节点服务器同时完全掌握本机控制权 |

## 快速开始

> [!NOTE]
> **前置条件（Linux/amd64 Docker 主机）：**
> - 准备一个公网域名，并在宿主机 TCP `443` 上提供可信 TLS。
> - 在主机和云厂商防火墙放行 UDP `3478`（IPv4 与 IPv6）用于 STUN。
> - 主控需要能够访问 Tailscale OAuth/设备 API 及各成员节点域名（若成员节点使用私网测试 IP，需在主控配置中显式设置 `allowed_node_cidrs`）。

### 1. 启动容器

下载 [`docker-compose.example.yaml`](docker-compose.example.yaml)（或克隆仓库），创建属于 UID/GID `10001` 的持久化 `data` 目录并启动容器：

```sh
curl -fsSLO https://raw.githubusercontent.com/lsy223622/UniDERP/main/docker-compose.example.yaml
mkdir -p data
sudo chown -R 10001:10001 data
sudo chmod 700 data
docker compose -f docker-compose.example.yaml pull
docker compose -f docker-compose.example.yaml up -d
```

官方镜像（`ghcr.io/lsy223622/uniderp:latest`）以非特权用户 `10001:10001` 运行在只读根文件系统上（Distroless 基础镜像，无 shell），仅将 `/run/uniderp` 挂载为私有 `tmpfs`。当 `/data` 为空时，UniDERP 会自动生成引导配置（`setup_required: true`）并开放管理服务等待初始化。

### 2. 配置反向代理

将管理相关路径（`/manage/`、`/api/v1/`、`/cluster/v1/`）转发到端口 `3378`，其余流量转发到 `derper` 的 `3377` 端口。记得先把精确路径 `/manage` 重定向到 `/manage/`，避免落入 DERP 默认路由。

Nginx 配置片段（放入你已有的 HTTPS `server {}` 块中）：

```nginx
location = /manage {
    return 301 /manage/;
}

location ~ ^/(manage|api/v1|cluster/v1)/ {
    proxy_pass http://127.0.0.1:3378;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_buffering off;
    proxy_request_buffering off;
    proxy_read_timeout 3600s;
}

location / {
    proxy_pass http://127.0.0.1:3377;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
    proxy_buffering off;
    proxy_request_buffering off;
    proxy_read_timeout 3600s;
}
```

> [!TIP]
> 管理服务（`:3378`）与中继数据面（`:3377`）刻意拆开监听，这样在尚未完成初始设置或重启 `derper` 期间，管理网页依然可以正常访问。如果你的反向代理运行在另一个容器内，请让它们加入同一个 Docker 私有网络，不要直接写 `127.0.0.1`。STUN 直接走 UDP `3478`，不经过 HTTP 反代。

<details>
<summary>Caddy 反向代理配置示例</summary>

```caddy
derp.example.com {
    redir /manage /manage/ permanent
    @control path /manage/* /api/v1/* /cluster/v1/*
    handle @control {
        reverse_proxy 127.0.0.1:3378
    }
    handle {
        reverse_proxy 127.0.0.1:3377
    }
}
```

</details>

### 3. 在网页完成初始化设置

浏览器访问 `https://你的域名/manage/`：

1. 设置首位管理员账号与密码（12–72 字节），提交后自动登录。
2. 选择当前实例的角色：**单节点**、**主控** 或 **成员节点**。
3. 填写本机公网域名、监听地址、公开 DERP/STUN 端口和 TLS 模式，点击**保存**并**应用**。

<details>
<summary>无交互 / 自动化 CLI 初始化（跳过网页首次创建管理员）</summary>

创建一个仅 UID `10001` 可读的临时文件 `/data/admin-password`（切勿把密码写进命令行参数或日志），通过本地 admin socket 初始化后立即删除该文件：

```sh
docker exec uniderp uniderp controller init \
  --username admin --password-file /data/admin-password
rm -f data/admin-password
```

</details>

### 4. 绑定 Tailnet 并更新 DERP map

1. 打开**我的 Tailnet → 绑定 Tailnet**。
2. 填入 Tailscale **General Settings** 中的规范 `T...` Tailnet ID，以及仅授予 `devices:core:read` 权限的专用 OAuth client secret（[Tailscale OAuth 文档](https://tailscale.com/docs/features/oauth-clients)）。UniDERP 会自动从 secret 提取 client ID。
3. 点击 Tailnet 下的**显示 DERP map**：
   - 复制或下载生成的 `derpMap` JSON，**或者**
   - 展开**合并到 Tailscale 配置**，粘贴你完整的 JSON/HuJSON 策略原文，按需勾选默认/自定义 DERP 选项，生成并复制完整配置后到 Tailscale 管理控制台审阅保存（[自定义 DERP 文档](https://tailscale.com/docs/reference/derp-servers/custom-derp-servers)）。

策略合并全程只在你的浏览器内存中运行，UniDERP 不会、也无权自动修改你在 Tailscale 的配置。

### 5. 在客户端验证连通性

在已绑定 Tailnet 的任意设备上运行 `tailscale netcheck`，确认自定义 `900–999` DERP 区域正常返回延迟且 STUN 探测成功即可。

## 成员节点与共享流程

### 加入成员节点

主控与成员节点可共用同一份 [`docker-compose.example.yaml`](docker-compose.example.yaml)（或参考 [`config.node.example.yaml`](config.node.example.yaml) 编写 `./data/config.yaml`），每台主机保持各自的 `/data` 目录即可。

1. 在主控面板的**我的节点 → 添加 DERP 节点**中填入成员节点的精确公网域名，生成有效期 **30 分钟**的一次性注册码。
2. 在成员节点主机上，通过网页**本机节点**页面填入主控 HTTPS 地址与注册码加入，或写入受保护的临时文件后用 CLI 注册：
   ```sh
   docker exec uniderp-node uniderp node enroll \
     --controller https://control.example.com --code-file /data/enrollment-code
   rm -f data/enrollment-code
   ```

注册过程会同时验证节点的持久 Ed25519 私钥（`/data/node/node.key`）以及主控对其公网 HTTPS `443` 域名控制权（`/cluster/v1/domain-challenge/`）的校验。主控内置中继遵循相同的注册机制（在**单节点**模式下会自动完成准备）。

### 跨 Tailnet 共享授权

- **自己的 Tailnet → 自己的节点：** 选择后直接生效（单节点模式下新绑定的自有 Tailnet 会自动授予本机节点权限）。
- **第三方 Tailnet → 其他提供者的节点：**
  1. 使用方在**节点列表**发起**申请使用**。
  2. 节点提供者在**收到的使用申请**中点击**批准使用**。
  3. 使用方在**节点使用授权**中点击**确认使用**，之后设备公钥才会被放行。

> [!NOTE]
> DERP map 只负责让客户端发现节点。即使一份旧的 DERP map 仍留在 Tailscale 配置里，一旦在 UniDERP 中撤销了授权，中继就会拒绝对应设备接入。

## 带宽调度与有效期

### 按 Tailnet 公平限速（QoS）

- **自用 / 共享组划分：** 提供者可配置总载荷预算（默认 `100 Mbps`）和自用/共享组权重（默认 `8:2`）。双方持续竞争时约按 80% / 20% 分配，任一方空闲时对方可借用闲置带宽。
- **权重公平性：** 共享组内的多个 Tailnet 按各自权重分配份额，多台设备或并发连接不会放大权重。支持可选的共享组或单 Tailnet 硬上限限制借用；修改规则即时下发，无需重新确认共享授权。
- **RX / TX 独立计量：** 上行与下行采用各自独立的字节调度器，按中继载荷字节计量（不含传输层/TLS 开销），两者互不抢占预算。
- **成员本地独立限速：** 成员本机管理员可单独设置 `max_budget_bps`（`0` 为不另加限制）。各方向实际调度上限取 `min(主控预算, 本地限速)`；主控下发更高预算时策略仍可正常应用，不会覆写本地限速或篡改原始缓存策略。

### 过期时间与在线撤销

- **离线有限存活：** 任意设备权限会在以下四个时间点中**最早到达的一个**自动失效：
  1. **身份缓存保留期**（默认 `24 小时`，仅在完整 OAuth 同步成功后刷新，失败或部分刷新不续期）
  2. **主控联系保留期**（默认 `24 小时`，仅在真实心跳成功后刷新）
  3. **显式授权截止时间**（若设置）
  4. **Tailscale 设备密钥过期时间**
- **在线撤销：** 面板会分别展示主控 `desired`、节点 `received` 和子进程 `applied` 的策略版本。`derper` 上报应用撤销策略后，既有活跃 DERP 连接会被立即关闭。

## TLS 与反向代理

| 部署方式 | `tls_mode` | `cert_mode` | 适用说明 |
| --- | --- | --- | --- |
| **反向代理终止 TLS** *(推荐)* | `external` | `none` | Nginx / Caddy / OpenResty 处理公网 HTTPS，`derper` 仅在本地明文监听（`127.0.0.1:3377`）。 |
| **直连 Let's Encrypt** | `passthrough` | `letsencrypt` | `derper` 直接在 `:443` 终止 TLS（参考 [`docker-compose.letsencrypt.example.yaml`](docker-compose.letsencrypt.example.yaml)，需 `NET_BIND_SERVICE` 权限）。 |
| **手动 PEM 证书** | `passthrough` | `manual` | `derper` 加载本地 PEM 证书链与私钥（支持网页上传），可配合非 `443` 端口映射。 |

> [!IMPORTANT]
> 即使采用 `passthrough` 直连 TLS，仍需保留一个转发到 `:3378` 的 HTTPS 管理反代入口，否则 `derper` 停止或证书失效时你将无法打开管理面板；同时确保公网 HTTPS `443` 上的 `/cluster/v1/domain-challenge/` 可达。

<details>
<summary>直连 Let's Encrypt 配置（独立主机 & 已有 HTTP 反代之后）</summary>

在 `config.yaml` 中配置 `server.derp`：

```yaml
server:
  hostname: relay.example.com
  derp:
    listen: ":443"
    stun_listen: ":3478"
    tls_mode: passthrough
    cert_mode: letsencrypt
    cert_dir: /data/certs
```

- **独立公网主机：** 放行并映射 TCP `80` 和 `443`（可直接使用 [`docker-compose.letsencrypt.example.yaml`](docker-compose.letsencrypt.example.yaml)）。
- **已有终止 TLS 的 HTTP 反代：** TLS-ALPN 无法穿过终止 TLS 的反代，请把该域名的 `/.well-known/acme-challenge/` 转发到 `derper` 内部 HTTP `80` 端口（可仅映射至回环地址），通过 [HTTP-01 验证](https://letsencrypt.org/docs/challenge-types/#http-01-challenge)签发证书。
- 首次签发在启动就绪检查阶段预留了约 2 分钟窗口。备份和迁移时请完整保留 `cert_dir`（包含 ACME 账号私钥）。

</details>

<details>
<summary>手动证书、非 443 端口映射与 Nginx HTTPS 回源配置</summary>

1. 可直接在网页**本机设置**上传 PEM 证书链和私钥，或在 `cert_dir` 下放置与域名同名的 `<hostname>.crt`（含完整中间链）和 `<hostname>.key`（如 `relay.example.com.crt` / `relay.example.com.key`），权限仅允许 UID `10001` 读取。
2. 如需使用非 `443` 端口（例如宿主机 `3489` 映射容器 `3377`）：
   ```yaml
   server:
     hostname: relay.example.com
     derp:
       listen: ":3377"
       stun_listen: ":3478"
       tls_mode: passthrough
       cert_mode: manual
       cert_dir: /data/certs
   ```
   记得在控制台修改该节点资源的**公开 DERP TCP 端口**（及 STUN UDP 端口）并重新导出 Tailnet DERP map；同时保留 HTTPS `443` 用于主控域名核验。
3. 本机回环验证 SNI 与证书链：
   ```sh
   curl --resolve relay.example.com:3489:127.0.0.1 \
     https://relay.example.com:3489/derp/probe
   ```
4. 若 Nginx 终止公网 TLS 后再走 HTTPS 回源到 `passthrough` 后端，务必开启后端 SNI 与证书链校验（Nginx 默认不发 SNI、不校验证书且校验深度仅为 `1`）：
   ```nginx
   proxy_pass https://127.0.0.1:3489;
   proxy_ssl_server_name on;
   proxy_ssl_name relay.example.com;
   proxy_ssl_verify on;
   proxy_ssl_trusted_certificate /etc/ssl/certs/ca-certificates.crt;
   proxy_ssl_verify_depth 3;
   ```

</details>

## 日常运维与 CLI

### CLI 命令速查

所有管理子命令默认通过本地 Unix socket（`/run/uniderp/admin.sock`，可用 `--socket <路径>` 覆盖）与运行中的守护进程通信：

| 命令 | 用途说明 |
| --- | --- |
| `uniderp version` | 查看 UniDERP 版本、Git commit、锁定的 Tailscale 版本及补丁 ID |
| `uniderp serve [--config path] [--derper binary]` | 启动守护进程（容器默认入口） |
| `uniderp controller init --username NAME --password-file PATH` | 通过受保护密码文件初始化首个管理员 |
| `uniderp controller recover --user-id ID --password-file PATH` | 本地重置被锁定的管理员密码 |
| `uniderp node enroll --controller URL --code-file PATH` | 通过一次性注册码文件加入主控集群 |
| `uniderp config reload` | 热重载 `config.yaml`（监听地址、TLS、域名变更仍需重启） |
| `uniderp derp restart` | 重启托管的 `derper` 子进程 |

常用 Docker 运维命令与本机健康检查端点（`127.0.0.1:9090` → `/health/live`、`/health/ready`、`/health/startup`）：

```sh
docker run --rm --entrypoint /usr/local/bin/uniderp ghcr.io/lsy223622/uniderp:latest version
docker exec uniderp uniderp config reload
docker exec uniderp uniderp derp restart
docker stop --time 30 uniderp
```

### 备份与恢复

> [!IMPORTANT]
> 请在停机后（或使用包含 WAL 的一致性 SQLite 快照）**完整打包整个 `/data` 目录**：
> - `config.yaml`
> - `controller.sqlite` **及配套的 `controller.key`**（缺密钥无法解密已保存的 OAuth 凭据）
> - `/data/node/`（`node.key`、注册记录、策略缓存、`.watermark` 与 derper 身份密钥）
> - `certs/`（手动证书或 ACME 证书及账号密钥）
>
> 遇到故障或冲突时切勿擅自删除节点私钥或换空数据库。

<details>
<summary>切换实例运行模式（单节点 / 主控 / 成员节点）</summary>

完成首次设置后，只能由选定的本机管理员在**本机设置 → 切换运行模式**中切换（普通配置保存或 `config reload` 无法改变模式）：

- **主控 → 单节点 / 成员节点：** 会先撤销所有远程授权，直到在线节点确认已应用空策略、或离线节点的历史已发许可被证明全部到期；取消切换不会恢复已撤销的授权。
- **转为成员节点：** 将主控数据库与配套密钥加密封存到状态目录，仅保留选定的本机管理员账号。
- **成员节点 → 主控 / 单节点：** 默认建立全新集群；如需找回原集群，可显式选择**恢复本机封存的集群**（保留当前管理员密码，旧登录会话、注册码与已撤销授权保持失效）。
- 所有切换均保留本机域名、端口、TLS 配置与本地带宽上限。

</details>

<details>
<summary>更换域名、成员退群与节点身份冲突处理</summary>

- **更换节点域名或删除节点：** 先在控制台暂停节点，等待在线节点确认应用空策略后再执行。更换域名会保留原有 Ed25519 节点身份，并要求重新通过 HTTPS `443` 域名校验，完成后保持暂停直至手动重新启用。
- **成员主动退出集群：** 即使主控已失联，成员管理员依然可以在**本机设置**里退出。退出会关闭既有 DERP 连接并清除注册信息与策略缓存，同时保留 `node.key` 和本地总限速。
- **节点身份冲突恢复：** 严禁两个运行中的进程共用同一个 `node.key`。若发生密钥复制，请先停止多余副本，再在主控页面选择保留的实例恢复。重启中的节点最多可能需要等待完整的 90 秒旧心跳租约窗口后才能续期会话。

</details>

<details>
<summary>从 v1（MultiDERP）迁移</summary>

UniDERP v2 会直接拒绝加载 `version: 1` 配置并报错提示迁移，且旧版 `tsnet` verifier 状态无法转换为 v2 的 OAuth 凭据或共享授权。

1. 停止旧版 MultiDERP/UniDERP，完整备份原配置、数据目录及准确镜像版本（v1 历史镜像保留在 `ghcr.io/lsy223622/multiderp`）。
2. 为 v2 创建独立的 `/data` 目录和 `version: 2` 配置文件（参考 [`config.example.yaml`](config.example.yaml) / [`config.node.example.yaml`](config.node.example.yaml)）。
3. 重新初始化平台账号、录入 `devices:core:read` 只读 OAuth 凭据、注册节点、重建共享授权，并更新各 Tailnet 的 DERP map。

</details>

## 从源码构建

UniDERP 使用 **Go 1.27.4**，需要同时编译主程序与基于固定版本 `tailscale.com v1.106.7` 打补丁后的 `derper`：

```sh
CGO_ENABLED=0 go build -trimpath -o uniderp ./cmd/uniderp
go run ./scripts/build-derper -out derper
UNIDERP_TEST_DERPER="$PWD/derper" go test ./...
go vet ./...
node --test scripts/test-ui-i18n.cjs scripts/test-derp-policy.cjs scripts/test-derp-policy-ui.cjs
docker build --build-arg UNIDERP_VERSION=v2-local \
  --build-arg UNIDERP_COMMIT="$(git rev-parse HEAD)" -t uniderp:v2-local .
```

[`scripts/build-derper`](scripts/build-derper/main.go) 会自动核验上游版本、commit、module checksum 与 [`patches/tailscale/uniderp.patch`](patches/tailscale/uniderp.patch) 的 SHA-256 摘要，同步 `golang.org/x/crypto` 与 `golang.org/x/net` 版本，并在编译前运行补丁包的单元测试。相关固定版本和基础镜像摘要统一记录在 [`release-manifest.yaml`](release-manifest.yaml)。

## 平台支持与开源协议

- **容器镜像：** 发布于 `ghcr.io/lsy223622/uniderp`（支持 `linux/amd64` 与 `linux/arm64` 多架构）。稳定版 tag（`vX.Y.Z`）会同步更新 `:latest`，预发布 tag（如 `v2.0.0-rc.3`）不会更新 `:latest`；生产环境建议固定使用镜像 digest。
- **其他平台：** CI 包含 `windows/amd64` 编译检查，目前暂不提供 Windows 发行压缩包。
- **许可与文档：** [GNU GPL v3](LICENSE) · [安全说明](SECURITY.md) · [第三方声明](THIRD_PARTY_NOTICES.md) · [更新日志](CHANGELOG.md)
