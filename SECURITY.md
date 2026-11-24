# Security Policy

## Supported Versions

| Version | Status | Notes |
| --- | --- | --- |
| `v2.x` | Supported | Active platform release (`ghcr.io/lsy223622/uniderp`) |
| `v1.x` | Legacy / Rollback only | Historical MultiDERP images remain on `ghcr.io/lsy223622/multiderp` |

## Reporting a Vulnerability

Please report suspected vulnerabilities **privately** using this repository's [GitHub Security Advisories](https://github.com/lsy223622/UniDERP/security/advisories).

If private reporting is unavailable, open a minimal public issue asking for a private contact channel without sharing exploit details. **Never post** OAuth secrets, passwords, node private keys, enrollment codes, device-key inventories, or database backups in public issues.

---

## Trust Model

- **Trusted Operators:** The platform administrator, controller host administrator, and relay providers sit inside the trust boundary.
- **Host & Relay Visibility:** A relay host operator or provider controls the process enforcing its local policy and can inspect host memory, state files, system clocks, and relay metadata/traffic volumes. Local audit records do not provide tamper resistance against a host administrator with root access.
- **Data Plane Isolation:** Tailscale's WireGuard encryption protects all relayed peer payloads. Sharing a DERP relay does not merge tailnets or override Tailnet ACLs/grants, and relay hosts require no Tailscale node membership.
- **Client Verification:** Tailscale clients must prove possession of an admitted node private key via the DERP protocol — knowing an allowed public key alone is insufficient.

## Authentication, Credentials & Access Control

- **Read-Only Tailscale OAuth:** Configure a dedicated OAuth client granted only `devices:core:read`. UniDERP requests that scope for device synchronization (though a successful read cannot prove the OAuth client itself lacks broader scopes configured in Tailscale). Credentials stay on the controller, encrypted at rest using `controller.key`; protect `controller.sqlite` and `controller.key` together.
- **Platform Accounts & Sessions:** Platform passwords are independent of Tailscale OAuth and stored hashed. Browser sessions use `__Host-uniderp_session` cookies (`HttpOnly`, `Secure`, `SameSite=Strict`), CSRF token checks (`X-CSRF-Token`), and server-side RBAC enforcement.
- **First-Run Web Setup:** `POST /api/v1/setup` accepts same-origin JSON requests only while zero administrator accounts exist. Any existing administrator (even if disabled) permanently closes web setup; lockout recovery is restricted to the local admin Unix socket (`controller recover`).
- **Node Identity & Enrollment:** Member nodes authenticate via their persistent Ed25519 identity and scoped node sessions isolated from platform account APIs. Enrollment codes are single-use, expire in 30 minutes, and bind to a specific node resource, private-key proof, and HTTPS `443` domain verification.
- **Sharing & Time Bounds:** Cross-tailnet sharing requires *Request → Provider Approval → Applicant Confirmation* (a provider's own tailnets activate directly). Exported DERP maps advertise endpoints only and do not authorize keys.
- **Expiration & Revocation:** Device access ends at the earliest of identity-cache retention (`24h` default, extended only on complete OAuth syncs), controller-contact retention (`24h` default), explicit grant expiry, or Tailscale device-key expiry. Online revocations close active connections once `derper` applies the updated policy; offline nodes use cached snapshots only up to their original absolute deadlines. Cache revision/digest watermarks reject stale or inconsistent policy snapshots.

## Deployment Hardening

- **Least Privilege Container:** Run as UID/GID `10001` with a read-only root filesystem, writable `0700` `/data` volume, and private `/run/uniderp` `tmpfs`. Direct TLS on privileged ports (`80`/`443`) requires only `NET_BIND_SERVICE` — never `--privileged` or `CAP_NET_ADMIN`.
- **Network Isolation:** Keep `/run/uniderp/admin.sock`, the HTTP management listener (`:3378`), health endpoints (`127.0.0.1:9090`), and external-TLS DERP HTTP backend (`127.0.0.1:3377`) private behind a trusted HTTPS reverse proxy or local interface. Domain probes reject redirects and private/unsafe destinations unless explicitly permitted via `allowed_node_cidrs`.
- **Secrets & Backups:** Supply bootstrap passwords and enrollment codes via protected files (`--password-file` / `--code-file`) and delete temporary files after use. Back up `controller.sqlite` (including WAL) consistently alongside `controller.key` and `/data/node/`. Stop duplicate node processes before resolving identity conflicts — never delete keys or swap empty state to bypass failures.
