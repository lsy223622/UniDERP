<div align="center">

# UniDERP

**Share self-hosted Tailscale DERP relays across independent tailnets — with a Web console, per-tailnet bandwidth fairness, and zero client modifications.**

[![Release](https://img.shields.io/github/v/release/lsy223622/UniDERP?label=release)](https://github.com/lsy223622/UniDERP/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/lsy223622/UniDERP/ci.yml?branch=main&label=CI)](https://github.com/lsy223622/UniDERP/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.27.3-00ADD8?logo=go&logoColor=white)](go.mod)
[![Docker](https://img.shields.io/badge/Docker-linux%2Famd64%20%7C%20arm64-2496ED?logo=docker&logoColor=white)](Dockerfile)
[![License: GPL v3](https://img.shields.io/github/license/lsy223622/UniDERP)](LICENSE)

**English** · [简体中文](README.zh-CN.md)

[Preview](#console-preview) · [Features](#features) · [Architecture](#architecture) · [Quick Start](#quick-start) · [TLS & Proxy](#tls--reverse-proxy) · [Operations](#operations--cli) · [Build](#building-from-source)

</div>

---

Tailscale's built-in `derper` verification only checks devices inside a single tailnet. If you run your own DERP servers and want to share them with friends or across separate tailnets — without giving up server ownership, merging networks, or patching Tailscale clients — UniDERP bridges that gap.

A single **Controller** syncs device public keys via read-only Tailscale OAuth, manages sharing approvals, and pushes bounded admission & QoS policies over HTTPS to **Member relays** (plus an optional built-in relay on the controller host). Each relay enforces policies locally through a patched `derper`.

## Console Preview

<p align="center">
  <a href="docs/screenshots/console-overview-en.png">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/console-overview-dark.png">
      <img src="docs/screenshots/console-overview-en.png" alt="UniDERP Web Console Overview showing 4 ready DERP nodes, 3 connected tailnets, cross-tailnet sharing grants, and built-in node status" width="100%">
    </picture>
  </a>
</p>
<p align="center">
  <sub><strong>Cluster Overview</strong> — Live status across member relays, connected tailnets, cross-tailnet grants, and the built-in node (Light &amp; Dark themes).</sub>
</p>

<table>
  <tr>
    <td width="50%" valign="top">
      <a href="docs/screenshots/tailnets-derpmap-en.png">
        <img src="docs/screenshots/tailnets-derpmap-en.png" alt="UniDERP My Tailnets view showing homelab-prod, team-dev, edge-iot, DERP map JSON export, and browser-local policy merger" width="100%">
      </a>
      <p align="center"><sub><strong>Tailnets &amp; DERP Map Export</strong> — Read-only OAuth sync, per-tailnet <code>derpMap</code> JSON, and browser-local HuJSON policy merger.</sub></p>
    </td>
    <td width="50%" valign="top">
      <a href="docs/screenshots/qos-bandwidth-en.png">
        <img src="docs/screenshots/qos-bandwidth-en.png" alt="UniDERP Bandwidth Rules view showing 200 Mbps RX/TX budget, 80%/20% owner/shared split bar, and per-tailnet hard limits" width="100%">
      </a>
      <p align="center"><sub><strong>Per-Tailnet Bandwidth Scheduling (QoS)</strong> — Independent RX/TX schedulers with owner/shared contention split, idle borrowing, and hard caps.</sub></p>
    </td>
  </tr>
</table>

<details>
<summary>More console views (Node runtime telemetry &amp; Chinese UI)</summary>

- [Node runtime telemetry &amp; HTTPS DERP / UDP STUN endpoint checks](docs/screenshots/node-runtime-en.png)
- [Dark mode overview](docs/screenshots/console-overview-dark.png)
- [Simplified Chinese console overview](docs/screenshots/console-overview-zh.png)

</details>

## Features

- **Stock Tailscale Clients** — Works with official Tailscale apps over the standard DERP protocol and custom DERP maps. WireGuard encryption and Tailnet ACLs stay completely in Tailscale's hands.
- **3-Step Cross-Tailnet Sharing** — Your own tailnets connect to your own relays right away. Sharing with another user follows a clear *Request → Provider Approve → Applicant Confirm* handshake.
- **Read-Only OAuth Device Sync** — Uses a dedicated `devices:core:read` OAuth client encrypted at rest on the controller (`controller.key`). Relay hosts never need to join any tailnet.
- **Fair Per-Tailnet Bandwidth (QoS)** — Independent RX and TX payload schedulers with a `100 Mbps` default budget and `8:2` owner/shared split, idle bandwidth borrowing, per-tailnet weights, and local node ceilings.
- **Bounded Offline Access & Instant Revocation** — Permissions enforce absolute expiration deadlines across outages and restarts, and online revocations immediately close active DERP connections once `derper` applies the update.
- **Built-in Web Console** — Bilingual UI (**English** / **简体中文** with auto-detection and in-place switching), System/Light/Dark themes, scoped RBAC (*Controller Admin*, *Node Provider*, *Member*, *Local Node Admin*), live rates, and DERP/STUN endpoint probes.
- **Browser-Local Policy Merger** — Paste your full Tailscale JSON/HuJSON policy to merge UniDERP regions directly in browser memory — keeping comments, ACLs, and `null` exclusions intact while resolving `900–999` region ID collisions.
- **Flexible Deployment Modes** — Run as **Standalone**, **Controller**, or **Member node**, and switch roles safely from the Web UI.

## Architecture

```mermaid
flowchart LR
    TS["Tailscale API\n(Read-Only OAuth)"] -->|Sync device keys| CTRL
    ADMIN["Web / Admin\n(:3378 /manage/)"] --> CTRL["UniDERP Controller\n(SQLite + Encrypted Secrets)"]
    CTRL -->|HTTPS Control Stream\n/cluster/v1/| NODE["Member / Built-in Node\n(Policy Cache + Watermark)"]
    NODE -->|Protected Local IPC| DERP["Patched derper\n(:3377 DERP / :3478 STUN)"]
    CLIENTS["Stock Tailscale Clients"] <-->|DERP + STUN| DERP
```

| Mode | Role | Remote Relays & Sharing | Best For |
| --- | --- | --- | --- |
| **Standalone** | Controller + automatic built-in relay | Disabled (auto-grants owner's new tailnets) | Single-server self-hosters serving multiple personal/team tailnets |
| **Controller** | Cluster control plane + optional built-in relay | Full multi-provider enrollment & 3-step sharing | Pooling DERP servers across friends or organizations |
| **Member node** | Relay-only node joining an existing controller | Connects to one controller; keeps own local admin & bandwidth ceiling | Contributing a relay host while retaining full machine control |

## Quick Start

> [!NOTE]
> **Prerequisites (Linux/amd64 Docker host):**
> - A public DNS name pointing to your host with trusted TLS on TCP `443`.
> - UDP `3478` (IPv4 & IPv6) open in host and cloud firewalls for STUN.
> - Outbound HTTPS from the controller to Tailscale APIs and member relay domains (private relay IPs require explicit `allowed_node_cidrs` in controller config).

### 1. Start the container

Download [`docker-compose.example.yaml`](docker-compose.example.yaml) (or clone the repository), create a persistent `data` directory owned by UID/GID `10001`, and start UniDERP:

```sh
curl -fsSLO https://raw.githubusercontent.com/lsy223622/UniDERP/main/docker-compose.example.yaml
mkdir -p data
sudo chown -R 10001:10001 data
sudo chmod 700 data
docker compose -f docker-compose.example.yaml pull
docker compose -f docker-compose.example.yaml up -d
```

The container (`ghcr.io/lsy223622/uniderp:latest`) runs as non-root `10001:10001` on a read-only root filesystem (Distroless, no shell) with `/run/uniderp` mounted as a private `tmpfs`. On an empty `/data` directory, UniDERP automatically generates a bootstrap config (`setup_required: true`) and opens the management service.

### 2. Configure your reverse proxy

Route management paths (`/manage/`, `/api/v1/`, `/cluster/v1/`) to port `3378` and DERP relay traffic to port `3377`. Redirect the exact `/manage` path to `/manage/` so it doesn't fall through to `derper`.

Example Nginx server block (inside an existing HTTPS `server {}`):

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
> Management (`:3378`) is intentionally decoupled from `derper` (`:3377`), so the Web UI stays accessible during initial setup and relay restarts. If your reverse proxy runs in another container, attach both containers to a shared Docker network instead of `127.0.0.1`. STUN uses UDP `3478` directly and should not go through the HTTP proxy.

<details>
<summary>Caddy reverse proxy example</summary>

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

### 3. Complete initial setup

Open `https://YOUR-DOMAIN/manage/` in your browser:

1. Create the first administrator account (12–72 byte password). You will be signed in automatically.
2. Choose your instance mode: **Standalone**, **Controller**, or **Member node**.
3. Set your public hostname, listener addresses, public DERP/STUN ports, and TLS mode, then **Save** and **Apply**.

<details>
<summary>Headless / automated CLI initialization (skip web setup)</summary>

Create a temporary `/data/admin-password` file readable only by UID `10001` (keep passwords out of CLI flags and logs), initialize over the admin socket, and remove the file:

```sh
docker exec uniderp uniderp controller init \
  --username admin --password-file /data/admin-password
rm -f data/admin-password
```

</details>

### 4. Bind a Tailnet & update your DERP map

1. Go to **My Tailnets → Connect Tailnet**.
2. Enter your canonical Tailnet ID (`T...` from Tailscale **General** settings) and a dedicated OAuth client secret scoped **only** to `devices:core:read` ([Tailscale OAuth docs](https://tailscale.com/docs/features/oauth-clients)). UniDERP extracts the client ID automatically.
3. Click **Show DERP map** on your Tailnet:
   - Copy or download the generated `derpMap` JSON, **or**
   - Expand **Merge into Tailscale configuration**, paste your full JSON/HuJSON Tailscale policy, pick your default/custom DERP options, generate, and copy the merged policy back into the Tailscale Admin Console ([custom DERP docs](https://tailscale.com/docs/reference/derp-servers/custom-derp-servers)).

Everything in the policy merger runs strictly in browser memory — UniDERP never modifies your Tailscale policy automatically.

### 5. Verify from a Tailscale client

Run `tailscale netcheck` on any device in the bound tailnet and confirm your custom `900–999` DERP region reports a round-trip latency and STUN check succeeds.

## Member Relays & Sharing

### Joining a member relay

Both controllers and members can use [`docker-compose.example.yaml`](docker-compose.example.yaml) (or [`config.node.example.yaml`](config.node.example.yaml) as a starting point for `./data/config.yaml`) — each host keeps its own `/data` directory.

1. On the controller, the node provider goes to **My nodes → Add DERP node**, enters the member's exact public hostname, and copies the **30-minute single-use enrollment code**.
2. On the member host, enroll either via **Local node** in the member's Web console, or via CLI using a protected file:
   ```sh
   docker exec uniderp-node uniderp node enroll \
     --controller https://control.example.com --code-file /data/enrollment-code
   rm -f data/enrollment-code
   ```

Enrollment verifies both the node's persistent Ed25519 key (`/data/node/node.key`) and control of its public HTTPS `443` domain (`/cluster/v1/domain-challenge/`). The controller's built-in relay uses the exact same registration model (and is prepared automatically in **Standalone** mode).

### Sharing across tailnets

- **Your own tailnet → your own relay:** Active immediately upon selection (and auto-granted for new tailnets in Standalone mode).
- **Third-party tailnet → another provider's relay:**
  1. Tailnet owner clicks **Request access** in **Node list**.
  2. Relay provider approves in **Incoming requests**.
  3. Tailnet owner confirms in **Node access grants** before devices are admitted.

> [!NOTE]
> DERP maps are purely for client discovery. Even if an unapproved or revoked node stays in a tailnet's DERP map, the relay will reject its device keys.

## Bandwidth & Expiration

### Per-tailnet QoS scheduling

- **Owner / Shared Split:** Providers configure a total payload budget (`100 Mbps` by default) and group weights (`8:2` owner/shared by default). Under sustained contention, owner traffic receives ~80% and shared traffic ~20%; idle capacity from either group can be borrowed.
- **Weight Fairness:** Shared tailnets divide the shared group by Tailnet weight — opening more devices or connections does not multiply bandwidth share. Optional hard limits can cap group or per-tailnet borrowing, and rule updates take effect without re-confirming grants.
- **Separate RX / TX Budgets:** Receive and transmit directions use independent byte schedulers metering relay payload bytes (excluding transport/TLS overhead).
- **Local Member Ceilings:** Member admins keep an independent `max_budget_bps` local ceiling (`0` = no extra local limit). Each direction uses `min(controller budget, local limit)`. Receiving a higher controller budget applies cleanly without overwriting the local cap.

### Deadlines & revocation

- **Bounded Offline Survival:** A device remains authorized until the **earliest** of:
  1. **Identity cache retention** (`24h` default from last *complete* OAuth refresh; failed/partial syncs do not extend it)
  2. **Controller contact retention** (`24h` default from last successful heartbeat)
  3. **Explicit grant expiration** (if set)
  4. **Tailscale device key expiration**
- **Online Revocation:** The Web UI tracks `desired`, `received`, and `applied` policy revisions separately. Active DERP connections are closed immediately once `derper` reports the new policy applied.

## TLS & Reverse Proxy

| Setup | `tls_mode` | `cert_mode` | Notes |
| --- | --- | --- | --- |
| **Behind Reverse Proxy** *(Recommended)* | `external` | `none` | Proxy terminates TLS; `derper` listens on plain HTTP (`127.0.0.1:3377`). |
| **Direct Let's Encrypt** | `passthrough` | `letsencrypt` | `derper` terminates TLS on `:443` via [`docker-compose.letsencrypt.example.yaml`](docker-compose.letsencrypt.example.yaml) (uses `NET_BIND_SERVICE`). |
| **Manual PEM Certificate** | `passthrough` | `manual` | `derper` loads PEM cert/key from `cert_dir` (or uploaded via Web UI); supports non-`443` ports. |

> [!IMPORTANT]
> Even in `passthrough` mode, keep an HTTPS reverse proxy forwarding `/manage/`, `/api/v1/`, and `/cluster/v1/` to port `3378` so you can still access the console when `derper` is stopped and so `/cluster/v1/domain-challenge/` remains reachable over HTTPS `443`.

<details>
<summary>Direct Let's Encrypt configuration (standalone & behind an existing HTTP proxy)</summary>

Set `server.derp` in `config.yaml`:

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

- **Standalone host:** Expose TCP `80` and `443` (using [`docker-compose.letsencrypt.example.yaml`](docker-compose.letsencrypt.example.yaml)).
- **Behind a TLS-terminating HTTP proxy:** TLS-ALPN challenges cannot traverse a TLS-terminating proxy. Forward `/.well-known/acme-challenge/` for `relay.example.com` to `derper`'s internal HTTP port `80` (mapped to loopback on the host) so [HTTP-01](https://letsencrypt.org/docs/challenge-types/#http-01-challenge) succeeds.
- First issuance allows up to ~2 minutes during startup readiness checks. Always preserve the full `cert_dir` (including the ACME account key) in backups.

</details>

<details>
<summary>Manual certificates, non-443 ports & Nginx HTTPS upstream</summary>

1. Upload the PEM certificate chain and private key directly in **Local settings**, **or** place `<hostname>.crt` (leaf + intermediates) and `<hostname>.key` in `cert_dir` (`relay.example.com.crt` / `relay.example.com.key`), readable only by UID `10001`.
2. To run `derper` on a non-`443` backend port (e.g., mapping host `3489` → container `3377`):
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
   Update the node resource's **Public DERP TCP port** (and **Public STUN UDP port** if changed) in the console and re-export tailnet DERP maps. Keep HTTPS `443` reachable for controller domain verification.
3. Test loopback SNI verification:
   ```sh
   curl --resolve relay.example.com:3489:127.0.0.1 \
     https://relay.example.com:3489/derp/probe
   ```
4. If Nginx terminates public TLS and re-encrypts to a `passthrough` backend, enable upstream SNI and certificate verification (Nginx defaults to depth `1` and verification off):
   ```nginx
   proxy_pass https://127.0.0.1:3489;
   proxy_ssl_server_name on;
   proxy_ssl_name relay.example.com;
   proxy_ssl_verify on;
   proxy_ssl_trusted_certificate /etc/ssl/certs/ca-certificates.crt;
   proxy_ssl_verify_depth 3;
   ```

</details>

## Operations & CLI

### CLI reference

All administrative CLI commands communicate over the local Unix socket (`/run/uniderp/admin.sock` by default; override with `--socket <path>`):

| Command | Description |
| --- | --- |
| `uniderp version` | Print UniDERP version, git commit, pinned Tailscale version, and patch ID |
| `uniderp serve [--config path] [--derper binary]` | Run the daemon (container entrypoint) |
| `uniderp controller init --username NAME --password-file PATH` | Create the first administrator via protected password file |
| `uniderp controller recover --user-id ID --password-file PATH` | Reset a locked-out local administrator password |
| `uniderp node enroll --controller URL --code-file PATH` | Enroll a node using a single-use enrollment code file |
| `uniderp config reload` | Reload `config.yaml` (listener/TLS/hostname changes still require a restart) |
| `uniderp derp restart` | Restart the managed `derper` child process |

Useful Docker commands & local health probes (`127.0.0.1:9090` → `/health/live`, `/health/ready`, `/health/startup`):

```sh
docker run --rm --entrypoint /usr/local/bin/uniderp ghcr.io/lsy223622/uniderp:latest version
docker exec uniderp uniderp config reload
docker exec uniderp uniderp derp restart
docker stop --time 30 uniderp
```

### Backup & restore

> [!IMPORTANT]
> Stop the container (or take a consistent SQLite backup that includes the WAL) and back up the **entire `/data` directory** together:
> - `config.yaml`
> - `controller.sqlite` **and its matching `controller.key`** (restoring a DB without its matching key cannot decrypt OAuth secrets)
> - `/data/node/` (`node.key`, registration, cached policy, `.watermark`, and derper key)
> - `certs/` (manual certs or ACME certificates + account key)
>
> Never delete node keys or swap in an empty database to resolve a failure or conflict.

<details>
<summary>Switching instance modes (Standalone / Controller / Member)</summary>

After setup, mode changes can only be triggered by the selected local administrator in **Local settings → Switch instance mode** (saving `config.yaml` or `config reload` cannot change roles):

- **Controller → Standalone / Member:** Revokes all remote grants first, waiting until online nodes acknowledge an empty policy or offline nodes' historical permissions are proven expired. Cancellation does not restore revoked grants.
- **To Member:** Seals the controller database and matching `controller.key` into an encrypted archive in the state directory, keeping only the chosen local admin active.
- **Member → Controller / Standalone:** Starts a fresh cluster by default, or lets you explicitly pick **Restore this instance's archived cluster** (keeps current admin password; old sessions, codes, and revoked grants stay inactive).
- Hostname, ports, TLS configuration, and local bandwidth ceilings are preserved across all switches.

</details>

<details>
<summary>Domain changes, leaving a cluster & identity conflicts</summary>

- **Changing a relay domain or deleting a node:** Pause the node first and wait for the online relay to acknowledge the empty policy. A domain change keeps the node's Ed25519 identity, requires fresh HTTPS `443` verification, and leaves the relay paused until re-enabled.
- **Leaving a cluster:** Members can leave from **Local settings** even if the controller is unreachable. Local DERP connections close and registration/policy caches are cleared, while `node.key` and the local bandwidth ceiling are kept.
- **Copied node identity conflict:** Two active processes must never share the same `node.key`. Stop the duplicate instance, then select the surviving instance in the console to recover. A restarting node may wait up to the 90-second prior heartbeat lease window before renewing its session.

</details>

<details>
<summary>Migrating from v1 (MultiDERP)</summary>

UniDERP v2 rejects `version: 1` configurations with a migration error, and v1 `tsnet` verifier states cannot be converted into v2 OAuth secrets or grants.

1. Stop v1 and back up its config, full data directory, and exact image tag/digest (legacy v1 images remain on `ghcr.io/lsy223622/multiderp`).
2. Deploy v2 with a **separate** `/data` directory and `version: 2` config (see [`config.example.yaml`](config.example.yaml) / [`config.node.example.yaml`](config.node.example.yaml)).
3. Initialize accounts, re-enter `devices:core:read` OAuth credentials, re-enroll relays, recreate sharing grants, and update Tailnet DERP maps.

</details>

## Building from Source

UniDERP requires **Go 1.27.3** and builds two binaries (`uniderp` and the patched `derper` against pinned `tailscale.com v1.102.3`):

```sh
CGO_ENABLED=0 go build -trimpath -o uniderp ./cmd/uniderp
go run ./scripts/build-derper -out derper
UNIDERP_TEST_DERPER="$PWD/derper" go test ./...
go vet ./...
node --test scripts/test-ui-i18n.cjs scripts/test-derp-policy.cjs scripts/test-derp-policy-ui.cjs
docker build --build-arg UNIDERP_VERSION=v2-local \
  --build-arg UNIDERP_COMMIT="$(git rev-parse HEAD)" -t uniderp:v2-local .
```

[`scripts/build-derper`](scripts/build-derper/main.go) verifies the pinned upstream version, commit, module checksum, and [`patches/tailscale/uniderp.patch`](patches/tailscale/uniderp.patch) SHA-256 digest, aligns `golang.org/x/crypto` and `golang.org/x/net` pins, and runs the patched `derper` package tests. Pinned versions and base-image digests are recorded in [`release-manifest.yaml`](release-manifest.yaml).

## Platform Support & License

- **Containers:** Official multi-arch images are published for `linux/amd64` and `linux/arm64` at `ghcr.io/lsy223622/uniderp`. Stable tags (`vX.Y.Z`) update `:latest`; prerelease tags (e.g., `v2.0.0-rc.3`) do not. Pin by image digest for immutable production deployments.
- **Other Architectures / OS:** Windows (`windows/amd64`) binaries are compiled in CI, but no Windows release archive is currently published.
- **License:** [GNU GPL v3](LICENSE) · [Security Policy](SECURITY.md) · [Third-Party Notices](THIRD_PARTY_NOTICES.md) · [Changelog](CHANGELOG.md)
