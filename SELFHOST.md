# NetBird 自托管事件版

这是面向单组织、单 Management 实例的独立社区衍生项目。此仓库包含 Server 和事件服务，最初基于 NetBird v0.85.0。配套 Dashboard 最初基于 Dashboard v2.101.0。[NetBird v0.85.0](https://github.com/netbirdio/netbird/tree/v0.85.0)、[Dashboard v2.101.0](https://github.com/netbirdio/dashboard/tree/v2.101.0)、[配套 Dashboard 仓库](https://github.com/starjoe/netbird-dashboard)

| 功能 | 用法 |
| --- | --- |
| 流量事件 | 在 **设置 → 网络资源** 开启。可指定设备组，可开启 Linux 内核流量计数。**流量事件** 支持搜索、日期、源、目的、协议、方向和事件类型筛选，设备详情也可以查看流量。 |
| 事件推送 | 运维人员配置 HTTPS Webhook 后，在 **流量事件** 或 **审计事件** 页面开启。 |
| 设备审批 | 在 **设置 → 身份验证** 开启。原有设备保留访问，之后通过 SSO 或 Setup Key 新注册的设备出现在 **设备** 列表中，获批前只连 Management。 |
| 界面语言 | 在头像菜单中选择 **Language / 界面语言**。支持英文、简体中文、繁体中文、西班牙语、法语、德语、巴西葡萄牙语、日语和韩语。浏览器会记住选择。设备名、策略名和其他用户数据按原值显示。 |

## 服务与上游升级

`netbird-events` 独立接收官方客户端的流量报告、存储记录并向 Webhook 推送流量和审计事件。Management 下发官方客户端原生上报配置、保留注册审批和需要登录的 Dashboard API。事件进程使用共享卷内的 Unix socket 查询设备身份、审批状态和审计事件。两者共享事件 SQLite 文件，Management 数据卷只挂给 Management。

官方客户端可直接使用。此版本的原生流量上报和设备审批需要配套的 Management 补丁。升级时在新版上游基线上合并该补丁，从同一份 Server 源码重建 Management 和事件镜像，并检查官方客户端注册、审批、上报以及 Dashboard 查询。两个后端镜像从同一源码版本构建，使用同一个事件卷部署到同一台机器。


两个仓库各自保留官方提交历史。GitHub Actions 每小时查询对应上游的正式发行版。发现新版本时创建一个以 `selfhost-traffic` 为目标的升级 PR，并测试合并后的源码。

| 仓库 | 检查 | 合并条件 |
| --- | --- | --- |
| Server | 构建 Management 和事件服务，验证客户端注册、设备审批、流量上报和 Webhook。 | 测试通过后由仓库维护者审核并合并。 |
| Dashboard | 运行单元测试并构建静态页面。 | 检查通过且分支满足保护规则时自动合并。 |

发生冲突时，升级 PR 会以草稿保留并报告失败。测试失败的 PR 同样会保留。解决冲突后先将草稿标为待审核。然后在对应仓库的 **Actions → Sync official releases → Run workflow** 输入该 PR 编号重新测试。普通 PR 也可以用同样的方法触发合并前的检查。如果当前版本已包含上游发行版，工作流会记录检查结果。同一仓库存在未处理的升级 PR 时，后续轮询会等待它处理完毕。

## 使用自动打包的镜像

合并后，GitHub Actions 会自动编译并打包 Linux amd64 Docker 镜像。打开 Server 和 Dashboard 各自最新的成功打包运行，在 **Artifacts** 下载并解压归档。Server 归档包含 `netbird-server:selfhost-events-split` 和 `netbird-events:selfhost`，两个镜像来自同一份源码。Dashboard 自动升级后的构建产物在对应的上游同步运行中。 [Server 打包](https://github.com/starjoe/netbird-server/actions/workflows/selfhost-build.yml)、[Dashboard 打包](https://github.com/starjoe/netbird-dashboard/actions/workflows/selfhost-build.yml)、[Dashboard 上游同步](https://github.com/starjoe/netbird-dashboard/actions/workflows/selfhost-upstream.yml)

```sh
docker load -i netbird-server-images-linux-amd64.tar.gz
docker load -i netbird-dashboard-linux-amd64.tar.gz
```

## 从源码构建

Dashboard 需要 Node.js 24，Docker 需要支持构建 Linux 容器。从同一个目录克隆两个仓库，再构建镜像。

```sh
git clone https://github.com/starjoe/netbird-server.git
git clone https://github.com/starjoe/netbird-dashboard.git
docker build -f netbird-server/combined/Dockerfile.multistage -t netbird-server:selfhost-events-split netbird-server
docker build -f netbird-server/combined/Dockerfile.multistage --target events -t netbird-events:selfhost netbird-server
(cd netbird-dashboard && npm ci && NEXT_PUBLIC_DASHBOARD_VERSION="selfhost-$(git rev-parse --short HEAD)" npm run build)
docker build -f netbird-dashboard/docker/Dockerfile -t netbird-dashboard:selfhost-events-i18n-zh-cn-v2 netbird-dashboard
```

## 接入现有自托管环境

1. 备份原 Compose、配置文件和 Management 数据卷。保留现有的 `docker-compose.yml`、Dashboard 环境文件及数据卷，在同一目录放置 `compose.events.split.yaml`。该覆盖文件使用 NetBird 自带 Traefik 安装的 `netbird` 网络和服务名称。
2. 在部署目录的 `.env` 设置 `NETBIRD_DOMAIN` 和 `NB_SELFHOST_FLOW_SECRET`。新安装用 `openssl rand -base64 32` 生成密钥，从旧事件版升级时沿用原密钥。使用不同的流量接收域名或 HTTPS 端口时，设置客户端可访问的 `NB_SELFHOST_FLOW_URL`，并让下面的入口路由匹配该域名。
3. 如需推送，设置 `NB_SELFHOST_FLOW_WEBHOOK`（HTTPS）、`NB_SELFHOST_FLOW_WEBHOOK_ACCOUNT`（管理员调用 `GET /api/accounts` 得到的账户 ID）和可选的 `NB_SELFHOST_FLOW_WEBHOOK_TOKEN`。事件服务持有推送令牌。
4. 从旧版 `compose.events.yaml` 升级时，先执行下方迁移。已有社区版且首次启用流量事件时，可直接启动。

```sh
docker compose -f docker-compose.yml -f compose.events.split.yaml config --quiet
docker compose -f docker-compose.yml -f compose.events.split.yaml up -d netbird-server netbird-events dashboard
```

自有反向代理须将下列入口转发到事件服务。其余现有入口保持原代理配置。

| 入口 | 上游 |
| --- | --- |
| `/flow.FlowService/` | `netbird-events:8080`，使用 HTTP/2 gRPC（h2c） |
| `/ws-proxy/flow` | `netbird-events:8080`，传递 WebSocket Upgrade |

事件服务在反向代理后接受连接，TLS 由反向代理终止。事件 SQLite 文件和内部 socket 位于 `events_data` 卷中。

### 从旧事件版迁移

停止旧 Management，确认没有其他进程写入旧流量数据库，再将 SQLite 文件及仍存在的 WAL 文件复制到空的事件卷。以下命令适用于旧数据库位于标准目录 `/var/lib/netbird` 的部署，并使用原 Compose 项目名称及相同的项目目录执行。

```sh
docker compose -f docker-compose.yml -f compose.events.yaml stop netbird-server
docker compose -f docker-compose.yml -f compose.events.split.yaml run --rm --no-deps \
  --entrypoint /bin/sh netbird-server -ec '
    old=/var/lib/netbird/selfhost-traffic.sqlite
    new=/var/lib/netbird-events/selfhost-traffic.sqlite
    test -f "$old"
    test ! -e "$new"
    chmod 700 /var/lib/netbird-events
    install -m 600 "$old" "$new"
    if [ -f "$old-wal" ]; then
      install -m 600 "$old-wal" "$new-wal"
    fi
  '
```

原 `compose.events.yaml` 和旧的双镜像压缩包仍可用于上一版本。新版本上线后产生的流量记录留在新卷，直接回退不会自动合并这些记录。回退到社区版前请先处理待审批设备，以免改变这些设备的访问结果。

## 推送与保留期

事件服务保留七天流量记录。推送使用 HTTPS POST，`X-NetBird-Event-Type` 为 `audit` 或 `traffic`，接收端应使用 `Idempotency-Key` 去重。流量推送失败会重试，受七天保留期限制。审计推送只读取最近七天内、且在本次开启后产生的记录。Datadog、S3 和 Firehose 可由 Webhook 接收方转发。

## 许可证

上游版权声明和许可证随源码保留。[Server LICENSE](LICENSE)、[Dashboard LICENSE](https://github.com/starjoe/netbird-dashboard/blob/selfhost-traffic/LICENSE)
