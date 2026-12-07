---
page_title: "Version compatibility with 3x-ui"
subcategory: "Guides"
description: |-
  Which 3x-ui releases are tested, what changed between them, and how the provider handles version-specific features.
---

# Version compatibility with 3x-ui

The 3x-ui panel evolves quickly, and some releases introduce breaking API changes that affect the provider. This guide documents which versions are supported, what changed between them, and how to pin the version you need.

## Terraform CLI support

The provider supports the two newest stable Terraform minor lines, using the latest patch release of each. The exact supported and tested releases are declared in [`terraform-versions.json`](https://github.com/batonogov/terraform-provider-threexui/blob/main/terraform-versions.json). Older minor lines and prereleases are outside this support policy.

CI reads the manifest and runs the full acceptance suite for every listed release against the default 3x-ui panel version. The panel-version compatibility matrix and PostgreSQL suite use the manifest's `default_version`. When a new stable Terraform minor is released, replace the oldest line with the new one, update patch pins, and require green CI before merging the support change. Support is not extended automatically to an untested release through a floating `latest` selector.

This policy covers Terraform CLI. It does not declare OpenTofu compatibility; OpenTofu is not part of this CI matrix.

## Support policy

The provider officially supports every released patch across all supported 3x-ui minor lines — see the compatibility table in the README. The acceptance matrix exercises only the latest supported patch listed in `compat-versions.json` for each minor line on each push to `main` and every pull request; weekly flake tracking uses the same selection. Earlier patches remain supported but are not tested on every run. The table below retains previously tested releases. Older lines (2.9.x, 3.0.x and earlier) were dropped from the test matrix in provider v3.4.0; 3.1.x was dropped when 3.7.x was added; 3.2.x was dropped when 3.8.x was added.

## Compatibility table

<!-- sync-versions:begin -->
| 3x-ui version | Status | Notes |
| --- | --- | --- |
| v3.12.0 | Tested | Xray-core v26.11.9: the legacy `reverse` section no longer runs and unencrypted outbounds to private ranges are refused; multi-device WireGuard, a built-in MCP server and WeCom alerts are not modeled yet. See the v3.12.x notes below. |
| v3.11.0 | Tested | Kernel AmneziaWG and ranged client keepalive, per-client host bindings, SNI pools, host ordering, and Xray-core v26.10.21; fresh panels generate random first-user credentials. |
| v3.10.2 | Tested | Patch release on the v3.10.x API surface; review the v3.10.x template and protocol migrations before upgrading. |
| v3.10.0 | Tested | DNS/routing Lua scripts, DNS server IDs, private-CA outbound TLS, and xray-core v26.10.10 template migrations. |
| v3.9.0 | Tested | Incy client customization (`subIncy*`), external-subscription User-Agent, inbound `exclude_from_sub`, weekly client renewals (`reset_weekday`); inbound updates merge instead of reverting concurrent client/enable changes; xray-core v26.9.30 with WireGuard domain-strategy and xdns finalmask migrations. |
| v3.8.5 | Tested | Rebuilt subscription page; Xray survives a bad config (port-collision saves and enables are refused); large-fleet node sync; empty REALITY `min_client_ver` now means no minimum (xray-core v26.9.9). |
| v3.8.0 | Tested | TUIC v5 inbounds, AmneziaWG outbounds, a Discord notification bot (10 `discord*` settings), Happ client customization (`subHapp*`), `sub_profile_mode`, xray-core v26.9.9 with one-time template migrations, and hardened installs. |
| v3.7.0 | Tested | Native AmneziaWG inbounds, calendar-day client renewals with a per-client traffic reset cycle, inbound `disable_flow`, an IP-limit allowlist, and scoped API tokens. |
| v3.6.0 | Tested | Node `apiToken` becomes write-only ([3x-ui #5613](https://github.com/MHSanaei/3x-ui/pull/5613)); xray-core v26.7.28. |
| v3.5.0 | Tested | Host groups, MTProto multi-client support, Xray `env`, outbound `target_strategy`, and expanded balancer settings. |
| v3.4.2 | Tested | WireGuard multi-client support, `ldap_insecure_skip_verify`, and Xray Observatory/BurstObservatory. |
| v3.4.1 | Tested | Incy subscription routing injection settings. |
| v3.4.0 | Tested | SMTP notifications and expanded Telegram/subscription settings. |
| v3.3.1 | Tested | Live config apply; `panelProxy` replaced by the `panelOutbound` egress bridge. |
| v3.3.0 | Tested | `subThemeDir`, `warpUpdateInterval`, MTProto, and the node-sync surface. |
<!-- sync-versions:end -->

Older lines (3.2.x, 3.1.x, 3.0.x, 2.9.x and earlier) are no longer tested. The provider may still work, but compatibility is not guaranteed.

## v3.11.x scope and upgrade notes

The provider models the v3.11.0 panel, host-group, client, AmneziaWG, and node-status additions. MASQUE and XDRIVE remain unmodeled, as in v3.10.x; their raw configurations must not be managed with the typed inbound/outbound resources. Xray-core v26.10.21 renames the XDRIVE service from `Google Drive` to `google-drive` and changes finalmask/Lua/XDNS behavior; review raw JSON after upgrading rather than normalizing it back to the old spelling.

Fresh v3.11.0 installations generate random first-user credentials instead of `admin`/`admin`. Read them from the first-start log or set explicit credentials with `x-ui setting -username <user> -password <pass>` before configuring the provider. The repository's Docker acceptance tasks set the test credentials automatically.

Upstream details: [v3.11.0 release](https://github.com/MHSanaei/3x-ui/releases/tag/v3.11.0).

## v3.12.x scope and upgrade notes

The compatibility matrix tests the provider's existing resources on v3.12.0. `threexui_xray_reverse` is no longer usable: see the first upgrade note below. The following v3.12.0 additions are not exposed by the provider yet; configure them outside Terraform:

- Multi-device WireGuard (`wireguardDevices` and `wgDeviceLimit` on a client). Peers stay on `threexui_inbound`, and a peer edit that omits the devices keeps them.
- The inbound `preserveClientTraffic` switch, which keeps client usage when a scheduled inbound reset runs. An inbound update keeps the stored value.
- New panel settings: the WeCom bot (`wechat*`), `mcpEnable`, `publicIpRefreshMinutes`, `publicIpv4Override`, `publicIpv6Detect`, `publicIpv6Override`, `networkTrafficMode`, `networkTrafficInterface`, `nodeTrafficFetchTimeout`, `restartXrayOnClientDepleted`, `externalTrafficInformInterval`, `subHwidRejectWithConfig`, `subRateLimitEnable` and `subRateLimit`. Panel settings resources merge their fields into the panel's current settings document, so values configured elsewhere are kept. `restartXrayOnClientDepleted` is never written: until it is set in the panel, it keeps following `restart_xray_on_client_disable`. A value stored by an earlier provider build stays stored; clear it in the panel to restore the inheritance.
- XHTTP `downloadSettings` and `h2Params` on inbounds, and `logLevel` on freedom final rules. Do not set them on resources managed with the typed inbound and outbound resources: a write rebuilds the section and removes them.
- REALITY spare targets (`/panel/api/realityWatch`), client change history, HWID device bans and per-group host rules. Do not enable REALITY spare targets on an inbound managed by `threexui_inbound`: a target switch rewrites `target` and collapses `server_names` to one host, and the next apply reverts that switch.

Before upgrading a managed panel:

- Remove the legacy `reverse` section from the Xray template first, and take `threexui_xray_reverse` out of your configuration. The bundled Xray-core v26.11.9 removed the legacy reverse feature, refuses to start with it and the panel does not migrate it. Use `reverse_tag` on `threexui_inbound_client` and `vless_settings` instead. The provider refuses to create or update `threexui_xray_reverse` on Xray-core v26.11.9 or later.
- Xray-core v26.10.29 and later refuse an unencrypted VLESS or Trojan outbound whose server is in `100.64.0.0/10`, `198.18.0.0/15` or another non-RFC 1918 private range. With such an outbound in the Xray template the core does not start; add encryption or change the address first.
- The same core stops at startup on a scheduled geodata section with a file that is not a `.dat`, more than 100 assets, a cron it cannot parse or an `@every` interval under one minute.
- The panel validates the whole Xray template on every save in v3.12.0. While the template carries a refused outbound or geodata section, every write of the typed `threexui_xray_*` resources re-sends the template and fails with the panel's error, so fix the template in the panel before the first apply.
- The panel rewrites freedom final rules once: `blockDelay` becomes `delay`. The provider reads both spellings into `final_rule.block_delay`; refresh state after the upgrade. `block_delay` is valid only on `action = "block"` rules: the same rewrite deletes it from other rules, and Xray-core v26.11.9 rejects a template where a non-block rule carries it, so every `threexui_xray_outbounds` write then fails with `xray core rejects outbound`.
- `webDomain` and `subDomain` must be lowercase bare host names without a trailing dot. A scheme, port, path or inner space is refused on every settings save, so each panel settings apply fails until `web_domain` and `sub_domain` are fixed. The provider validates both at plan time on every panel version, so fix such a value in the configuration before upgrading the provider; older panels accept the canonical form unchanged.
- Inbound saves refuse more than before: VLESS `fallbacks` together with a `decryption` other than `none`, `env:` references in `listen`, `settings`, `stream_settings` or `sniffing`, and TUIC `max_idle_time` or `authentication_timeout` above 86400 seconds. The provider has no plan-time check for these; the apply fails with the panel's message.
- Every admin session is invalidated once, and each login now starts a fresh session. The provider logs in again on its own.

Upstream details: [v3.12.0 release](https://github.com/MHSanaei/3x-ui/releases/tag/v3.12.0).

## v3.10.x scope and upgrade notes

The compatibility matrix tests the provider's existing resources on the latest supported v3.10.x patch listed in `compat-versions.json`. DNS/routing `script`, DNS `server.id`, and TLS `use_system_ca` are modeled. MASQUE inbounds/outbounds, MASQUE and XDRIVE transports, and the new MTProto handshake-limit control are not yet exposed. Do not import or manage MASQUE/XDRIVE configurations with the typed inbound/outbound resources: unmodeled settings cannot round-trip and a write can remove them. The read-only `threexui_xray_config` data source can inspect the raw configuration.

Before upgrading a managed panel:

- Xray-core v26.10.10 uses bundled Mozilla roots for outbound TLS. Configure `stream_settings.tls_settings.use_system_ca = true` for upstream servers signed by a private CA installed on the panel host.
- The panel migrates xdns finalmasks to `names`/`addrs` and client-side UDP hopping to the `udphop` mask. Review any raw JSON in subscription settings and in `stream_settings.final_mask` after the upgrade; update Terraform configuration to the migrated shape before applying it again.
- Shadowsocks `2022-blake3-chacha20-poly1305` inbounds migrate to `2022-blake3-aes-256-gcm`. The panel also replaces invalid Shadowsocks-2022 server keys. Refresh state and update the configured method/key to match before the next apply.
- Upgrade cluster nodes as well as the master to receive the node-side synchronization and live client-update fixes.

Upstream details: [v3.10.0 release](https://github.com/MHSanaei/3x-ui/releases/tag/v3.10.0), [v3.10.2 release](https://github.com/MHSanaei/3x-ui/releases/tag/v3.10.2).

## Known issues

### v2.9.1 — `InstallXray` skips execution

In 3x-ui v2.9.1, the `InstallXray` API handler returns success without actually running the installation. This is an upstream bug fixed in later patches. The `threexui_xray_version` resource may report success while Xray is not updated. Upgrade to v2.9.2 or later to resolve this.

### v3.0.0+ — CSRF-protected requests

Starting with v3.0.0, 3x-ui requires a CSRF token for all unsafe HTTP methods (POST, PUT, DELETE). The provider handles this automatically:

1. On startup, it fetches an anonymous CSRF token from `GET /csrf-token` (v3.x only).
2. The token is sent as the `X-CSRF-Token` header on every mutating request.
3. On a 403 (stale token), the provider refreshes via `GET /panel/csrf-token` and retries once.

No configuration is needed on your end. The CSRF flow is transparent.

### v3.2.0+ — legacy inbound protocols removed upstream

3x-ui v3.2.0 removed the legacy `socks` and `dokodemo-door` protocol entries from the current upstream UI/API surface. Use `mixed` instead of `socks`, and `tunnel` instead of `dokodemo-door`. The provider keeps compatibility paths for older supported panels and imported state, but new configurations targeting v3.2.0+ should use the current protocol names.

## Breaking changes

### v2.9.0 — WireGuard MTU field

In 3x-ui v2.9.0, the WireGuard `mtu` attribute changed from a single integer to a list of two integers `[v4, v6]`. The provider schema exposes `mtu` as a list. If you are upgrading from v2.8.x, update your Terraform configuration:

```hcl
# Before (v2.8.x)
mtu = 1280

# After (v2.9.0+)
mtu = [1280, 1280]
```

WireGuard also gained `gateway` and `dns` list fields in v2.9.0.

### v2.9.0 — KCP congestion fields

The KCP congestion fields `congestion`, `read_buffer_size`, and `write_buffer_size` were replaced by `cwnd_multiplier` and `max_sending_window`. Update your KCP stream settings if you used these attributes.

### v2.9.0 — Sniffing exclusions

The sniffing block gained `ips_excluded` and `domains_excluded` fields. These are optional and backward-compatible — existing configurations are unaffected.

### v3.0.0 — CSRF tokens

See [v3.0.0+ CSRF-protected requests](#v300--csrf-protected-requests) above. This is a breaking change in the 3x-ui API surface, not in the Terraform schema. The provider abstracts it away, but custom scripts or direct API calls targeting v3.0.0+ must include CSRF handling.

### v3.0.0 — Inbound `nodeId`

Inbound objects gained a `nodeId` field for the multi-node feature introduced in v3.0.0. The provider ignores this field in single-panel setups.

### v3.6.0 — Node `apiToken` is write-only

Starting with 3x-ui v3.6.0 ([#5613](https://github.com/MHSanaei/3x-ui/pull/5613)), the node API token is **write-only**: the panel no longer returns `apiToken` on `GET /panel/api/nodes`. The token must be stored at creation time.

The provider handles this transparently for `terraform apply` — the configured value is preserved in state across reads. However, `terraform import` cannot recover the token because the panel cannot echo it back. After importing a `threexui_node` resource on v3.6.0+, set `api_token` (or `api_token_wo`) in your configuration and run `terraform apply` to persist it:

```hcl
import {
  to = threexui_node.example
  id = "1"
}

resource "threexui_node" "example" {
  name      = "de-fra-1"
  address   = "node1.example.com"
  port      = 2053
  api_token = "your-token-here" # must be provided — panel won't return it
}
```

## Version-aware test skipping

The provider's acceptance test suite uses `requireMinVersion(t, "vX.Y.Z")` to skip tests that rely on features not present in older 3x-ui versions. This is intentional: the same test binary runs against every supported version, and feature-gated tests are skipped automatically based on the `THREEXUI_VERSION` environment variable.

Current version gates:

- **v2.9.0+**: mixed protocol inbound, WireGuard `mtu` as list, `gateway`, `dns`, sniffing `ips_excluded`/`domains_excluded`, KCP `cwnd_multiplier`/`max_sending_window`.
- **v2.9.2+**: XHTTP padding fields and the compact subscription JSON fragment/noises format.
- **v2.9.4+**: outbound `final_rule` and VLESS `reverse_tag`.
- **v3.0.0+**: CSRF-protected unsafe requests, inbound `nodeId`, multi-node surface, API token endpoint.
- **v3.0.2+**: tunnel `rewrite_address`, `rewrite_port`, and `allowed_network`; default trusted proxy CIDRs; subscription email-in-remark default.
- **v3.2.0+**: the client API surface the provider auto-detects; `mixed`/`tunnel` replace legacy `socks`/`dokodemo-door`; client `group` and panel `panel_proxy` are available.
- **v3.2.7+**: `tun` is available as an alias for the tunnel inbound.
- **v3.3.0+** (matrix floor): `subThemeDir` and `warpUpdateInterval` settings; node-sync multi-node surface.
- **v3.3.1+**: inbound `subSortIndex`, `shareAddr`/`shareAddrStrategy`; `panelProxy` renamed to `panelOutbound` (outbound egress bridge).
- **v3.4.0+**: SMTP notifications; expanded Telegram and subscription settings; an inbound's `xhttp_settings.xmux` is left out of the panel's own Xray configuration and replaces `sub_json_mux` in the JSON subscription (v3.3.x passes it to the panel's Xray and adds `sub_json_mux` as well).
- **v3.4.1+**: Incy client routing injection in subscription output.
- **v3.4.2+**: WireGuard multi-client fields, LDAP TLS verification control, and Xray Observatory/BurstObservatory.
- **v3.5.0+**: host groups, MTProto per-client FakeTLS fields, Xray environment variables, outbound target strategy, and expanded balancer settings.
- **v3.6.0+**: inbound `traffic_reset_day`, SMTP `From` header, subscription format auto-detection, and node `api_token_wo`.
- **v3.7.0+**: inbound `disable_flow`, per-client calendar renewals (`reset_day`, `reset_max`) and traffic reset cycle (`traffic_reset`, `traffic_reset_day`), panel `ip_limit_allowlist`, subscription `sub_json_observatory`, and the `threexui_sub_balancer` resource (JSON-subscription balancers; older panels fail with an error naming the version).
- **v3.8.0+**: `threexui_sub_balancer` `member_weights` (v3.7.x discards them, so the provider fails the apply instead of storing a balancer without them); Hysteria `masquerade.x_forwarded` takes effect (older xray-core ignores it), and a salamander `final_mask` with `packetSize` is exported as the `gecko` share-link variant.
- **v3.10.0+**: the panel rejects a salamander `final_mask` password shorter than 4 bytes on save; the provider checks it at plan time on every version.
- **v3.11.0+**: `node_down_threshold`, `sub_host_sort_mode`, `sub_clash_remote_dns`, host-group SNI pools/CIDR counts, client host bindings, AmneziaWG kernel mode and keepalive ranges, and node `unavailable_metrics`.
- **v3.12.0+**: freedom `final_rule.block_delay` also reads the `delay` spelling the panel migrates to; `threexui_xray_reverse` refuses Create and Update on Xray-core v26.11.9 and later, so its acceptance test runs only on older panels. `web_domain` and `sub_domain` must be lowercase bare host names (validated at plan time on every version).

Tests without `requireMinVersion` run on all supported versions (v3.3.0+).

## Selecting a 3x-ui version

The provider communicates with whatever 3x-ui version is running on your host. To pin the panel version in Docker:

```bash
# Set the 3x-ui image tag
export THREEXUI_VERSION=v3.12.0

# Start the container
docker compose up -d
```

In `docker-compose.yaml`, the image tag is parameterized via `${THREEXUI_VERSION:-v3.12.0}`, so omitting the variable defaults to the latest tested version.

For the Terraform provider itself, use the latest release from the [Terraform Registry](https://registry.terraform.io/providers/batonogov/threexui). The single provider binary supports all 3x-ui versions listed in the compatibility table above.

## Related

- [Backup-as-code](backup-as-code.md) — version your panel state alongside your infrastructure.
- [Server migration](server-migration.md) — migrate between servers running the same or different 3x-ui versions.
- [Bulk client onboarding](bulk-clients.md) — add many clients at once, compatible with all supported versions.
