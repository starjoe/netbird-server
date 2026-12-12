# NetStar 自托管事件版

这是面向单组织、单 Management 实例的独立社区衍生项目。此仓库包含 Server 和事件服务，最初基于 NetBird v0.85.0。配套 Dashboard 最初基于 Dashboard v2.101.0。[NetBird v0.85.0](https://github.com/netbirdio/netbird/tree/v0.85.0)、[Dashboard v2.101.0](https://github.com/netbirdio/dashboard/tree/v2.101.0)、[配套 Dashboard 仓库](https://github.com/starjoe/netstar-dashboard)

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

使用附有 `BUILD.txt` 的构建时，在两个解压目录中分别执行 `sha256sum -c SHA256SUMS`。将后端构建记录中 `Source` 链接末尾的 40 位提交号写入 Compose 目录的 `.env`，变量名为 `NETSTAR_SERVER_REVISION`。更新后从控制台的 **源码与许可** 页面下载并核对两个组件的对应源码。

合并后，GitHub Actions 会自动编译并打包 Linux amd64 Docker 镜像。打开 Server 和 Dashboard 各自最新的成功打包运行，在 **Artifacts** 下载并解压归档。Server 归档包含 `netbird-server:selfhost-events-split` 和 `netbird-events:selfhost`，两个镜像来自同一份源码。Dashboard 自动升级后的构建产物在对应的上游同步运行中。 [Server 打包](https://github.com/starjoe/netstar-server/actions/workflows/selfhost-build.yml)、[Dashboard 打包](https://github.com/starjoe/netstar-dashboard/actions/workflows/selfhost-build.yml)、[Dashboard 上游同步](https://github.com/starjoe/netstar-dashboard/actions/workflows/selfhost-upstream.yml)

```sh
docker load -i netbird-server-images-linux-amd64.tar.gz
docker load -i netbird-dashboard-linux-amd64.tar.gz
```

## 从源码构建

Dashboard 需要 Node.js 24，Docker 需要支持构建 Linux 容器。从同一个目录克隆两个仓库，再构建镜像。

```sh
git clone https://github.com/starjoe/netstar-server.git
git clone https://github.com/starjoe/netstar-dashboard.git
mkdir -p dist
git -C netstar-server archive --format=tar.gz -o ../dist/server-source.tar.gz HEAD
git -C netstar-dashboard archive --format=tar.gz -o ../dist/dashboard-source.tar.gz HEAD
docker build -f netstar-server/combined/Dockerfile.multistage --build-arg NETSTAR_REVISION="$(git -C netstar-server rev-parse HEAD)" -t netbird-server:selfhost-events-split netstar-server
docker build -f netstar-server/combined/Dockerfile.multistage --target events -t netbird-events:selfhost netstar-server
(cd netstar-dashboard && npm ci && NETSTAR_SOURCE_ARCHIVE=../dist/dashboard-source.tar.gz \
  NETSTAR_SERVER_SOURCE_ARCHIVE=../dist/server-source.tar.gz \
  NEXT_PUBLIC_DASHBOARD_VERSION="selfhost-$(git rev-parse --short HEAD)" npm run build)
docker build -f netstar-dashboard/docker/Dockerfile -t netbird-dashboard:selfhost-events-i18n-zh-cn-v2 netstar-dashboard
```

## 从官方自托管覆盖升级

### 1. 核对部署类型与版本

在官方部署目录运行 `docker compose config --services` 和 `docker compose config --networks`。覆盖文件适用于包含 `netbird-server`、`dashboard` 和 `netbird` 网络的单组织、单 Management 实例。沿用原部署目录、Compose 项目名（含原来的 `-p` 或 `COMPOSE_PROJECT_NAME`）和 Management 数据卷，现有用户、设备、策略、Setup Key 与登录设置随原数据一并使用。

| 现有部署 | 切换方式 |
| --- | --- |
| 合并式部署，Server `v0.85.0`、Dashboard `v2.101.0` | 使用下方步骤覆盖镜像并新增事件服务。 |
| 较旧的合并式部署 | 先按官方说明升级到扩展基线并验证，再切换镜像。 |
| `management`、`signal` 和 `relay` 等各自运行的旧部署 | 先完成官方合并容器迁移，再按上方版本条件切换。 |
| Server 或 Dashboard 高于扩展基线 | 等各自的对应上游版本合入扩展仓库，使用匹配版本的镜像。 |

查版本时可查看 Dashboard 左下角的版本信息，同时用 `docker compose images` 记录切换前的官方镜像。后续使用更新的构建产物时，以上游升级 PR 的版本与构建运行的提交为准。[官方升级说明](https://docs.netbird.io/selfhosted/maintenance/upgrade)、[官方合并容器迁移指南](https://docs.netbird.io/selfhosted/migration/combined-container)

### 2. 准备镜像、覆盖文件和环境变量

1. 备份原 `docker-compose.yml`、`config.yaml`、`dashboard.env`、`.env`（若存在）和自有反向代理配置。记录当前官方镜像的版本或摘要，并保留可供回滚的本地镜像。
2. 按[自动打包的镜像](#使用自动打包的镜像)导入三个镜像。GitHub Actions 提供 Linux amd64 镜像，其他架构可从源码构建。Server 和事件镜像使用同一次打包的产物。
3. 将同一 Server 构建提交中的 [`compose.events.split.yaml`](compose.events.split.yaml) 复制到 `docker-compose.yml` 同一目录。保留原文件，启动时把覆盖文件放在第二个 `-f`。这样会沿用原来的 Management 配置、存储和 Dashboard 登录环境。
4. 在原目录 `.env` 中设置 `NETBIRD_DOMAIN` 为现有域名（例如 `netbird.example.com`），将 `openssl rand -base64 32` 的输出填入 `NB_SELFHOST_FLOW_SECRET`。已有事件版沿用原密钥。流量接收走不同域名或 HTTPS 端口时，设置客户端可访问的 `NB_SELFHOST_FLOW_URL`，并配置该地址的代理路由。
5. 如需推送，在 `.env` 设置 `NB_SELFHOST_FLOW_WEBHOOK` 为 HTTPS 地址、`NB_SELFHOST_FLOW_WEBHOOK_ACCOUNT` 为目标账户 ID，可同时设置 `NB_SELFHOST_FLOW_WEBHOOK_TOKEN`。管理员可通过 `GET /api/accounts` 查询账户 ID。

### 3. 校验、备份数据并切换

从旧的 `compose.events.yaml` 事件版切换时，先执行[旧事件数据库迁移](#从旧事件版迁移)。从官方版切换时，Compose 会创建独立的 `events_data` 卷，用于流量事件和进程间通信。

```sh
docker compose -f docker-compose.yml -f compose.events.split.yaml config --quiet
docker compose -f docker-compose.yml -f compose.events.split.yaml config --images
```

确认镜像为 `netbird-server:selfhost-events-split`、`netbird-events:selfhost` 和 `netbird-dashboard:selfhost-events-i18n-zh-cn-v2`。选在维护窗口停止原 Management，备份完整数据卷后切换。下面是使用官方默认 `/var/lib/netbird` 路径的 SQLite 部署示例。在使用外部数据库时，一并备份对应数据库。[官方备份与恢复说明](https://docs.netbird.io/selfhosted/maintenance/backup)

```sh
backup_dir="./netbird-data-before-upgrade-$(date +%Y%m%d-%H%M%S)"
mkdir -m 700 "$backup_dir"
docker compose -f docker-compose.yml stop netbird-server
docker compose -f docker-compose.yml cp -a netbird-server:/var/lib/netbird/ "$backup_dir/"
```

备份成功后，在相同项目内启用覆盖文件，并检查三个服务的状态。后续操作扩展版时沿用这两个 `-f` 参数。

```sh
docker compose -f docker-compose.yml -f compose.events.split.yaml up -d --pull never netbird-server netbird-events dashboard
docker compose -f docker-compose.yml -f compose.events.split.yaml ps
```

### 自有反向代理

官方内置 Traefik 使用覆盖文件中的 `websecure`、`letsencrypt` 和 `netbird` 网络设置。使用自有代理时，给现有代理增加下表的两条路由。代理容器与事件服务在同一 Docker 网络时可以使用 `netbird-events:8080`。代理运行在 Docker 宿主机上时，可在覆盖文件的 `netbird-events` 服务下加入 `ports: ["127.0.0.1:18082:8080"]`，并将下表的上游地址改为 `127.0.0.1:18082`。[官方自有反向代理说明](https://docs.netbird.io/selfhosted/external-reverse-proxy)

| 入口 | 上游 |
| --- | --- |
| `/flow.FlowService/` | `netbird-events:8080`，使用 HTTP/2 gRPC（h2c） |
| `/ws-proxy/flow` | `netbird-events:8080`，传递 WebSocket Upgrade |

事件服务在反向代理后接受连接，TLS 由反向代理终止。事件 SQLite 文件和内部 socket 位于 `events_data` 卷中。

### 验证和回滚

1. 在原域名登录 Dashboard，检查现有用户、设备、策略、路由和 Setup Key，确认至少一台原有设备可访问已配置的网络资源。
2. 在 **设置 → 网络资源** 启用流量事件，用一台受支持的客户端产生连接后查看 **流量事件**。配置了 Webhook 时，在事件页面开启推送，检查接收端是否收到记录。
3. 如需审批，在 **设置 → 身份验证** 启用，然后用一台测试设备验证注册和审批。已有设备保留访问，新注册设备（含 Setup Key 注册）获批后才可访问网络。

回滚前先处理扩展版的待审批设备，并备份事件卷以便保留升级后产生的流量记录。停止扩展服务，用备份的原 Compose、配置和官方镜像恢复。若切换期间迁移过数据库，启动旧镜像前按官方恢复流程恢复到切换前的数据快照。[官方备份与恢复说明](https://docs.netbird.io/selfhosted/maintenance/backup)

```sh
docker compose -f docker-compose.yml -f compose.events.split.yaml stop dashboard netbird-events netbird-server
# 确认原配置、官方镜像和需要恢复的数据已就绪。
docker compose -f docker-compose.yml up -d --pull never netbird-server dashboard
```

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

仓库默认采用 [BSD-3-Clause](LICENSE)。[Combined](combined/LICENSE)、[Management 与 Events](management/LICENSE)、[Signal](signal/LICENSE)、[Relay](relay/LICENSE)、[Proxy](proxy/LICENSE) 和 [身份迁移工具](tools/idp-migrate/LICENSE) 适用 AGPLv3。保留适用的版权、许可条件、免责条款和注明日期的修改记录。分发二进制时附上对应源码和构建脚本，向远程用户显著提供运行版本的免费源码入口。

上游版权声明和许可证随源码保留。[Server LICENSE](LICENSE)、[Dashboard LICENSE](https://github.com/starjoe/netstar-dashboard/blob/selfhost-traffic/LICENSE)
