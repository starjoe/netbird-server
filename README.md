<img src="netstar.png" width="64" alt="">

# NetStar Server

**English** · [简体中文](README.zh-CN.md)

## Self-hosted event edition

NetStar is maintained independently by starjoe and is based on [NetBird](https://github.com/netbirdio/netbird). Server and Events share one source revision and support NetBird clients.

This edition adds traffic event queries, HTTPS webhooks for traffic and audit events, and approval for newly registered peers to a single-organization deployment. `netbird-server` manages accounts, peer enrollment, and network policies. The separate `netbird-events` service receives, stores, and delivers events. The companion Dashboard supports nine interface languages. [Dashboard README](https://github.com/starjoe/netstar-dashboard/blob/selfhost-traffic/README.md)

### Dashboard compatibility

| Management server | What the companion Dashboard can use |
| --- | --- |
| Official Community Edition | Languages and the standard management features your server offers, such as peers, network policies, DNS, and audit events. Traffic events, event streaming, and peer approval require server support. |
| Self-hosted event edition | Peer approval comes from this Server. Traffic events require the event service. HTTPS delivery also requires a webhook destination configured for the account. |
| Official Enterprise Edition | The licensed features that the server exposes and that your account is authorized to use. |

[Official Community and Enterprise comparison](https://docs.netbird.io/selfhosted/enterprise)

### Upgrade an official self-hosted deployment

An official combined deployment with `netbird-server` and `dashboard` can switch to the extension images in the original Compose project. The upstream baselines of this edition are Server `v0.85.0` and Dashboard `v2.101.0`. Migrate earlier split-container deployments to the combined layout first. For a newer live installation, use builds based on matching upstream versions. [Official combined-container migration guide](https://docs.netbird.io/selfhosted/migration/combined-container)

1. Back up the original Compose files, configuration, identity provider settings, and Management data. Reuse the original project name, domain, and volumes.
2. Download and load the Docker images from successful Actions runs in both repositories. Copy `compose.events.split.yaml` from the Server build's commit into the existing Compose directory.
3. Set `NETBIRD_DOMAIN` to the current hostname in `.env`. For a new event service, generate `NB_SELFHOST_FLOW_SECRET` with `openssl rand -base64 32`. For a custom reverse proxy, add the two traffic ingestion routes from the deployment guide.
4. Validate the overlay and recreate the services in place. Sign in with your existing account and verify peers, policies, and Setup Keys before enabling events or approval.

```sh
docker compose -f docker-compose.yml -f compose.events.split.yaml config --quiet
docker compose -f docker-compose.yml -f compose.events.split.yaml up -d --pull never netbird-server netbird-events dashboard
```

[Full deployment and rollback guide in Simplified Chinese](SELFHOST.md#从官方自托管覆盖升级)

### Upstream sync and Docker images

The hourly job publishes a source release with the upstream tag after the reviewed branch integrates a stable version. The release identifies the fork commit, upstream version and dated changes. [NetStar Server releases](https://github.com/starjoe/netstar-server/releases)

GitHub Actions checks official stable releases hourly. An upgrade pull request runs build, peer approval, traffic ingestion, and webhook checks. After they pass, a maintainer reviews and merges the pull request. [Upstream sync runs](https://github.com/starjoe/netstar-server/actions/workflows/selfhost-upstream.yml)

Updates to `selfhost-traffic` package Server and the event service as Linux amd64 Docker images. Download and extract the archive from **Artifacts** on a successful run, then load both images with `docker load -i netbird-server-images-linux-amd64.tar.gz`. Artifacts are retained for 30 days. [Server image builds](https://github.com/starjoe/netstar-server/actions/workflows/selfhost-build.yml)

### Licenses and source

For builds with `BUILD.txt`, match the image digests to the deployed images. Verify the extracted archive with `sha256sum -c SHA256SUMS`. Set `NETSTAR_SERVER_REVISION` in the Compose `.env` to the full commit ID in the Server source link. The NetStar Dashboard uses that ID to link to this build from **Source & licenses**.

The repository defaults to [BSD-3-Clause](LICENSE). [Combined](combined/LICENSE), [Management and Events](management/LICENSE), [Signal](signal/LICENSE), [Relay](relay/LICENSE), [Proxy](proxy/LICENSE) and the [identity migration tool](tools/idp-migrate/LICENSE) use AGPLv3. Retain the applicable notices, conditions, disclaimers and dated changes. Supply corresponding source and build scripts with binaries and offer remote users free access to the exact modified source.

[Component notices and source obligations](NETSTAR-NOTICE.md)

## Upstream NetBird project

<div align="center">
  <p align="center">
    <img width="234" src="docs/media/logo-full.png" alt="NetBird logo"/>
  </p>
  <p align="center">
    <a href="https://sonarcloud.io/dashboard?id=netbirdio_netbird">
      <img src="https://sonarcloud.io/api/project_badges/measure?project=netbirdio_netbird&metric=alert_status" alt="SonarCloud alert status"/>
    </a>
    <a href="https://github.com/netbirdio/netbird/blob/main/LICENSE">
      <img src="https://img.shields.io/badge/license-BSD--3-blue" alt="BSD-3 License"/>
    </a>
    <a href="https://docs.netbird.io/discord-url">
      <img src="https://img.shields.io/badge/discord-@netbird-5865F2.svg?logo=discord&logoColor=white" alt="NetBird Discord"/>
    </a>
    <a href="https://forum.netbird.io">
      <img src="https://img.shields.io/badge/community%20forum-@netbird-red.svg?logo=discourse" alt="Community forum"/>
    </a>
    <a href="https://gurubase.io/g/netbird">
      <img src="https://img.shields.io/badge/Gurubase-Ask%20NetBird%20Guru-006BFF" alt="Gurubase: Ask NetBird Guru"/>
    </a>
  </p>
</div>

<p align="center">
  <strong>
    Start using NetBird at <a href="https://netbird.io/pricing">netbird.io</a>
    <br/>
    See <a href="https://docs.netbird.io/">Documentation</a>
    <br/>
    Join our <a href="https://docs.netbird.io/discord-url">Discord server</a> or our <a href="https://forum.netbird.io">Community forum</a>
  </strong>
  <br/>
  <br/>
  <strong>
    🚀 <a href="https://netbird.io/careers">We are hiring! Join us at https://netbird.io/careers</a>
  </strong>
</p>

> ### 🤖 NetBird Agent Network (Beta)
> Identity-aware access control for AI agents — keyless access to LLM APIs and private
> resources over the encrypted NetBird tunnel. See [`agent-network/`](agent-network/) or
> read the docs at **[netbird.ai](https://netbird.ai)**.

**NetBird combines a configuration-free peer-to-peer private network and a centralized access control system in a single platform, making it easy to create secure private networks for your organization or home.**

**Connect.** NetBird creates a WireGuard-based overlay network that automatically connects your machines over an encrypted tunnel, leaving behind the hassle of opening ports, complex firewall rules, VPN gateways, and so forth.

**Secure.** NetBird enables secure remote access by applying granular access policies while allowing you to manage them intuitively from a single place. Works universally on any infrastructure.

https://github.com/user-attachments/assets/10cec749-bb56-4ab3-97af-4e38850108d2

### Self-host NetBird (video)

[![Watch the video](https://img.youtube.com/vi/bZAgpT6nzaQ/0.jpg)](https://youtu.be/bZAgpT6nzaQ)

### Key features

| Connectivity | Management | Security | Automation | Platforms |
|---|---|---|---|---|
| ✓ [Kernel WireGuard](https://docs.netbird.io/about-netbird/why-wireguard-with-netbird) | ✓ [Admin Web UI](https://github.com/netbirdio/dashboard) | ✓ [SSO & MFA support](https://docs.netbird.io/how-to/installation#running-net-bird-with-sso-login) | ✓ [Public API](https://docs.netbird.io/api) | ✓ [Linux](https://docs.netbird.io/get-started/install/linux) |
| ✓ [Peer-to-peer connections](https://docs.netbird.io/about-netbird/how-netbird-works) | ✓ Auto peer discovery and configuration | ✓ [Access control: groups & rules](https://docs.netbird.io/how-to/manage-network-access) | ✓ [Setup keys for bulk provisioning](https://docs.netbird.io/how-to/register-machines-using-setup-keys) | ✓ [macOS](https://docs.netbird.io/get-started/install/macos) |
| ✓ Connection relay fallback | ✓ [IdP integrations](https://docs.netbird.io/selfhosted/identity-providers) | ✓ [Activity logging](https://docs.netbird.io/how-to/audit-events-logging) | ✓ [Self-hosting quickstart script](https://docs.netbird.io/selfhosted/selfhosted-quickstart) | ✓ [Windows](https://docs.netbird.io/get-started/install/windows) |
| ✓ [Routes to external networks](https://docs.netbird.io/how-to/routing-traffic-to-private-networks) | ✓ [Private DNS](https://docs.netbird.io/how-to/manage-dns-in-your-network) | ✓ [Traffic events](https://docs.netbird.io/manage/activity/traffic-events-logging) | ✓ [IdP groups sync with JWT](https://docs.netbird.io/manage/team/idp-sync) | ✓ [Android](https://docs.netbird.io/get-started/install/android) |
| ✓ [Domain-based DNS routes](https://docs.netbird.io/manage/dns/dns-aliases-for-routed-networks) | ✓ [Custom DNS zones](https://docs.netbird.io/manage/dns/custom-zones) | ✓ [Device posture checks](https://docs.netbird.io/how-to/manage-posture-checks) | ✓ [Terraform provider](https://registry.terraform.io/providers/netbirdio/netbird/latest) | ✓ [Android TV](https://docs.netbird.io/get-started/install/android-tv) |
| ✓ [Exit nodes](https://docs.netbird.io/manage/network-routes/use-cases/exit-nodes) | ✓ [Multiuser support](https://docs.netbird.io/how-to/add-users-to-your-network) | ✓ Peer-to-peer encryption | ✓ [Ansible collection](https://github.com/netbirdio/ansible-netbird) | ✓ [iOS](https://docs.netbird.io/get-started/install/ios) |
| ✓ [IPv6 dual-stack overlay](https://docs.netbird.io/manage/settings/ipv6) | ✓ [Multi-account profile switching](https://docs.netbird.io/client/profiles) | ✓ [SSH with central access policies](https://docs.netbird.io/manage/peers/ssh) | | ✓ [Apple TV](https://docs.netbird.io/get-started/install/tvos) |
| ✓ [Browser SSH & RDP](https://docs.netbird.io/manage/peers/browser-client) | | ✓ [Quantum-resistance with Rosenpass](https://netbird.io/knowledge-hub/the-first-quantum-resistant-mesh-vpn) | | ✓ FreeBSD |
| ✓ [Reverse proxy with auto-TLS](https://docs.netbird.io/manage/reverse-proxy) | | ✓ [Periodic re-authentication](https://docs.netbird.io/how-to/enforce-periodic-user-authentication) | | ✓ [pfSense](https://docs.netbird.io/get-started/install/pfsense) |
| | | | | ✓ [OPNsense](https://docs.netbird.io/get-started/install/opnsense) |
| | | | | ✓ [MikroTik RouterOS](https://docs.netbird.io/use-cases/homelab/client-on-mikrotik-router) |
| | | | | ✓ [OpenWrt](https://docs.netbird.io/get-started/install/openwrt) |
| | | | | ✓ [Synology](https://docs.netbird.io/get-started/install/synology) |
| | | | | ✓ [TrueNAS](https://docs.netbird.io/get-started/install/truenas) |
| | | | | ✓ [Unraid](https://docs.netbird.io/get-started/install/unraid) |
| | | | | ✓ [Proxmox](https://docs.netbird.io/get-started/install/proxmox-ve) |
| | | | | ✓ [Raspberry Pi](https://docs.netbird.io/get-started/install/raspberrypi) |
| | | | | ✓ [Serverless](https://docs.netbird.io/how-to/netbird-on-faas) |
| | | | | ✓ [Container](https://docs.netbird.io/get-started/install/docker) |

### Quickstart with NetBird Cloud

- Download and install NetBird at [https://app.netbird.io/install](https://app.netbird.io/install).
- Follow the steps to sign up with Google, Microsoft, GitHub or your email address.
- Check the NetBird [admin UI](https://app.netbird.io/).

### Quickstart with self-hosted NetBird

This is the quickest way to try self-hosted NetBird. It should take around 5 minutes to get started if you already have a public domain and a VM. Follow the [Advanced guide with a custom identity provider](https://docs.netbird.io/selfhosted/selfhosted-guide#advanced-guide-with-a-custom-identity-provider) for installations with different IdPs.

**Infrastructure requirements:**
- A Linux VM with at least **1 CPU** and **2 GB** of memory.
- The VM should be publicly accessible on TCP ports **80** and **443** and UDP port **3478**.
- A **public domain** name pointing to the VM.

**Software requirements:**
- Docker with the Compose plugin (Compose v2 or higher). See the [Docker installation guide](https://docs.docker.com/engine/install/).

**Steps**
- Download and run the installation script:
```bash
export NETBIRD_DOMAIN=netbird.example.com; curl -fsSL https://github.com/netbirdio/netbird/releases/latest/download/getting-started.sh | bash
```

### A bit on NetBird internals
- Every machine in the network runs the [NetBird client](client/), which manages WireGuard.
- Every client connects to the [Management Service](management/), which holds network state, manages peer IPs, and distributes updates to clients.
- Clients use ICE (via [pion/ice](https://github.com/pion/ice)) to discover connection candidates for peer-to-peer connections.
- Candidates are discovered with the help of [STUN](https://en.wikipedia.org/wiki/STUN) servers.
- Clients negotiate a connection through the [Signal Service](signal/), exchanging end-to-end encrypted messages with candidates.
- When NAT traversal fails (e.g. mobile carrier-grade NAT) and a direct p2p connection isn't possible, the system falls back to a [Relay Service](relay/) and a secure WireGuard tunnel is established through it.

<p float="left" align="middle">
  <img src="https://docs.netbird.io/docs-static/img/about-netbird/high-level-dia.png" width="700" alt="NetBird high-level architecture diagram"/>
</p>

See a complete [architecture overview](https://docs.netbird.io/about-netbird/how-netbird-works#architecture) for details.

### Reporting bugs and requesting features

NetBird uses a discussion-first workflow. Bug reports and feature requests start in
[Discussions](https://github.com/netbirdio/netbird/discussions), not as issues.

| What you want to do | Where to go |
| --- | --- |
| Report a bug, regression, or unexpected behavior | [Issue Triage](https://github.com/netbirdio/netbird/discussions/new?category=issue-triage) |
| Request a feature or share an idea | [Ideas & Feature Requests](https://github.com/netbirdio/netbird/discussions/new?category=ideas-feature-requests) |
| Ask about setup, configuration, or self-hosting | [Q&A / Support](https://github.com/netbirdio/netbird/discussions/new?category=q-a-support) |
| Report a security vulnerability | [Security policy](https://github.com/netbirdio/netbird/security/policy), never a public thread |

Our team and maintainers triage discussions, ask follow-up questions, check for duplicates,
and reproduce bugs. Validated reports are promoted to issues. This keeps the issue tracker a clear
answer to one question: what is the team working on.

Please search existing discussions and issues first, including closed ones. If something similar
already exists, upvote it and add your details there instead of opening a duplicate.

For bug reports, include your NetBird version, operating system, deployment type (Cloud,
self-hosted, Kubernetes, or Docker), reproduction steps, expected and actual behavior, and a debug
bundle where relevant:

```shell
netbird version
netbird status -d -A
netbird debug for 1m -A -S -U
```

`-U` uploads the bundle and prints a file key you can paste instead of attaching the archive.
`-A` anonymizes the output, which matters on a public thread. It masks most identifying details
but is not full redaction, so read the bundle before posting it. Two levels are available:

| Level | How to select | What it masks |
| --- | --- | --- |
| `default` | `-A` / `--anonymize` | Public IP addresses, IPv6 ULA addresses, MAC addresses, and domains other than `netbird.io`, `netbird.cloud`, `netbird.selfhosted`, and `netbird.stage`. IPv4 private, CGNAT, and link-local ranges are kept |
| `strict` | `--anonymize-level strict` (implies `-A`) | The above, plus IPv4 private, CGNAT, and link-local ranges, peer names in front of `netbird.cloud`, `netbird.selfhosted`, and `netbird.stage`, and WireGuard public keys. Labels under `netbird.io` are kept, since it only hosts infrastructure |

See [collecting a debug bundle](https://docs.netbird.io/help/troubleshooting-client#debug-bundle)
and the [CLI reference](https://docs.netbird.io/get-started/cli#debug-for) for details.

See [How to use Discussions, Issues, and Pull Requests](https://github.com/netbirdio/netbird/discussions/6075)
for the full workflow, or [SUPPORT.md](SUPPORT.md) for a shorter version.

### Contributing

Contributions are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) first. NetBird works ticket
first, anything that changes behavior needs an issue the team has agreed on before you open a pull
request.

### Community projects
- [NetBird installer script](https://github.com/physk/netbird-installer)
- [netbird-tui](https://github.com/n0pashkov/netbird-tui) - terminal UI for managing NetBird peers, routes, and settings
- [caddy-netbird](https://github.com/lixmal/caddy-netbird) - Caddy plugin that embeds a NetBird client for proxying HTTP and TCP/UDP traffic through NetBird networks

**Note**: The `main` branch may be in an *unstable or even broken state* during development.
For stable versions, see [releases](https://github.com/netbirdio/netbird/releases).

### Support acknowledgement

In November 2022, NetBird joined the [StartUpSecure program](https://www.forschung-it-sicherheit-kommunikationssysteme.de/foerderung/bekanntmachungen/startup-secure) sponsored by the Federal Ministry of Education and Research of the Federal Republic of Germany. Together with the [CISPA Helmholtz Center for Information Security](https://cispa.de/en), NetBird brings security best practices and simplicity to private networking.

![CISPA_Logo_BLACK_EN_RZ_RGB (1)](https://user-images.githubusercontent.com/700848/203091324-c6d311a0-22b5-4b05-a288-91cbc6cdcc46.png)

### Acknowledgements
We build on open source technologies like [WireGuard®](https://www.wireguard.com/), [Pion ICE](https://github.com/pion/ice), and [Rosenpass](https://rosenpass.eu). We greatly appreciate the work these projects are doing, and we'd love it if you could support them too (e.g., by starring or contributing).

### Legal
See [NetStar licensing](#licenses-and-source) and the LICENSE files in the relevant directories.

_WireGuard_ and the _WireGuard_ logo are [registered trademarks](https://www.wireguard.com/trademark-policy/) of Jason A. Donenfeld.
 

