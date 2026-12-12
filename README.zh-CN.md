<img src="netstar.png" width="64" alt="">

# NetStar Server

[English](README.md) · **简体中文**

## 自托管事件版

NetStar 由 starjoe 基于 [NetBird](https://github.com/netbirdio/netbird) 独立维护。Server 与 Events 从同一份源码构建，兼容 NetBird 客户端。

这个版本面向单组织自托管，提供流量事件查询、流量与审计事件的 HTTPS Webhook 推送，以及新注册设备审批。`netbird-server` 管理账户、设备注册和网络策略。独立的 `netbird-events` 服务接收、保存和推送事件。配套 Dashboard 支持 9 种界面语言。[Dashboard 中文 README](https://github.com/starjoe/netstar-dashboard/blob/selfhost-traffic/README.zh-CN.md)

### Dashboard 兼容性

| 管理服务 | 配套 Dashboard 可使用的功能 |
| --- | --- |
| 官方社区版 | 多语言以及当前 Server 提供的设备、网络策略、DNS、审计事件等常规管理功能。流量事件、事件推送和设备审批需要服务端支持。 |
| 自托管事件版 | 此仓库的 Server 提供设备审批。流量事件需要事件服务。HTTPS 推送还需要为当前账户配置 Webhook 目的地址。 |
| 官方企业版 | 服务端已授权、已配置，且当前账户有权限使用的企业功能。 |

[官方社区版与企业版对照](https://docs.netbird.io/selfhosted/enterprise)

### 覆盖升级官方自托管部署

使用官方合并式 `netbird-server` 和 `dashboard` 的单实例，可以在原 Compose 项目内换用扩展镜像。上游基线是 Server `v0.85.0` 和 Dashboard `v2.101.0`。旧的分容器部署先按官方指南迁移。现网版本较新时，使用同一上游版本的扩展构建。[官方合并容器迁移指南](https://docs.netbird.io/selfhosted/migration/combined-container)

1. 在原部署目录备份 Compose 文件、配置、登录提供方配置和 Management 数据。保留原项目名、域名及数据卷。
2. 从两个仓库成功的 Actions 运行下载镜像包并用 `docker load` 导入。将 Server 构建对应提交里的 `compose.events.split.yaml` 复制到原 Compose 目录。
3. 在 `.env` 将 `NETBIRD_DOMAIN` 设为原域名。首次部署事件服务时，用 `openssl rand -base64 32` 生成 `NB_SELFHOST_FLOW_SECRET`。使用自有反向代理时，按部署指南添加两条流量接收路由。
4. 校验覆盖文件并就地重建服务。使用原账号登录，确认现有设备、策略和注册密钥，再按需开启事件或审批。

```sh
docker compose -f docker-compose.yml -f compose.events.split.yaml config --quiet
docker compose -f docker-compose.yml -f compose.events.split.yaml up -d --pull never netbird-server netbird-events dashboard
```

[完整升级、代理配置与回滚指南](SELFHOST.md#从官方自托管覆盖升级)

### 上游同步与 Docker 镜像

上游稳定版合入经过审查的二开分支后，每小时的同步任务会用同名标签发布源码。每个版本列出二开提交、上游版本和注明日期的修改记录。[NetStar Server 发行版](https://github.com/starjoe/netstar-server/releases)

GitHub Actions 每小时检查官方正式版。升级 PR 会验证构建、设备审批、流量上报和 Webhook。检查通过后由维护者审核合并。[上游同步记录](https://github.com/starjoe/netstar-server/actions/workflows/selfhost-upstream.yml)

`selfhost-traffic` 更新后自动编译 Server 和事件服务，并打包为 Linux amd64 Docker 镜像。打开成功运行的 **Artifacts**，下载并解压后，运行 `docker load -i netbird-server-images-linux-amd64.tar.gz` 一次导入两个镜像。构建产物保留 30 天。[Server 镜像构建记录](https://github.com/starjoe/netstar-server/actions/workflows/selfhost-build.yml)

### 许可与源码

对于附有 `BUILD.txt` 的构建，核对镜像摘要，并在解压后执行 `sha256sum -c SHA256SUMS`。将 Server 源码链接中的 40 位提交号填入 Compose `.env` 的 `NETSTAR_SERVER_REVISION`。NetStar 控制台据此在 **源码与许可** 页面提供对应的后端源码。

仓库默认采用 [BSD-3-Clause](LICENSE)。[Combined](combined/LICENSE)、[Management 与 Events](management/LICENSE)、[Signal](signal/LICENSE)、[Relay](relay/LICENSE)、[Proxy](proxy/LICENSE) 和 [身份迁移工具](tools/idp-migrate/LICENSE) 适用 AGPLv3。保留适用的版权、许可条件、免责条款和注明日期的修改记录。分发二进制时附上对应源码和构建脚本，向远程用户显著提供运行版本的免费源码入口。

[各组件许可和源码交付说明](NETSTAR-NOTICE.md)

## 上游 NetBird 项目

NetBird 使用 WireGuard 连接设备，并提供集中式访问控制。客户端与 Management 服务同步设备和网络配置，通过 Signal 协商连接。无法建立直连时可以使用 Relay 中转。[NetBird 架构](https://docs.netbird.io/about-netbird/how-netbird-works#architecture)

- 官方自托管安装、反向代理与身份提供方配置见 [NetBird 文档](https://docs.netbird.io/selfhosted/selfhosted-quickstart)。
- 上游问题和建议可提交到 [NetBird Discussions](https://github.com/netbirdio/netbird/discussions)。安全漏洞通过[安全政策列出的私密渠道](https://github.com/netbirdio/netbird/security/policy)报告。
- 源码和上游贡献规则见[官方仓库](https://github.com/netbirdio/netbird)和[贡献指南](CONTRIBUTING.md)。

[各组件的许可](#许可与源码)以对应目录的 LICENSE 为准。WireGuard 及其标志是 Jason A. Donenfeld 的注册商标。[商标政策](https://www.wireguard.com/trademark-policy/)
