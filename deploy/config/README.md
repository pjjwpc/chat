# OpenIM Chat 配置目录

本目录是**容器化部署用的配置示例**，由仓库根 `config/` 复制而来，并按 docker 网络、
与 OpenIM Server 共用的基础设施账号做了调整，同时补充了中文注释。

运行方式：`deploy/docker-compose.yaml` 把本目录**只读**挂载到容器 `/app/config`，
6 个 Chat 服务都用 `-c /app/config` 启动；改完配置重启对应容器即可。

## 与仓库根 config/ 的差异（部署前请按环境核对）

| 文件 | 仓库默认值 | 本示例值 | 说明 |
|---|---|---|---|
| `discovery.yml` | `etcd: [ localhost:2379 ]` | `[ etcd:2379 ]` | **必须与 OpenIM Server 连同一个 etcd** |
| `mongodb.yml` | 本地开发地址与账号 | `[mongo:27017]`、`openIM`、`CHANGE_ME_MONGODB_PASSWORD`、`authSource: openim_v3` | 与 OpenIM Server 共用 `openim_v3` 库 |
| `redis.yml` | `[ 172.16.3.194:6379 ]`、空密码 | `[ redis:6379 ]`、`CHANGE_ME_REDIS_PASSWORD` | 与 OpenIM Server 共用同一个 Redis |
| `share.yml` | `apiURL: http://127.0.0.1:10002` | `http://openim-api:10002` | 指向 OpenIM Server 的 API 容器 |
| `log.yml` | `../../../../logs/`、`isStdout: false` | `/app/logs/`、`isStdout: true` | 容器内固定日志目录 + stdout |
| `chat-rpc-chat.yml` | `liveKit.url: ws://127.0.0.1:7880`、`casdoor.endpoint: http://localhost:8000`、真实 clientId/Secret | `ws://livekit:7880`、`http://casdoor.ktyy.com`、占位 clientId/Secret | 按实际环境替换 |

**未包含 `casdoor.yml`**：该文件在代码里没有任何 loader 引用（`pkg/common/config/env.go`
的文件名常量里没有它，chat-api 的 configMap 也不加载它），属于无效配置。
真正的 Casdoor 配置位置是 `config/chat-rpc-chat.yml` 的 `casdoor:` 段。

## 各文件作用

| 文件 | 作用 |
|---|---|
| `discovery.yml` | etcd 地址与 Chat 的 RPC 服务名（chat/admin/bot） |
| `mongodb.yml` | MongoDB 连接与账号（与 OpenIM 共用 `openim_v3`） |
| `redis.yml` | Redis 连接与账号 |
| `share.yml` | `openIM.apiURL`（OpenIM API 地址）、`openIM.secret`（必须与 OpenIM 一致）、`openIM.adminUserID`、`chatAdmin` |
| `log.yml` | 日志目录、轮转、级别、stdout |
| `chat-api-chat.yml` | 业务 API 监听端口 10008 |
| `chat-api-admin.yml` | 管理 API 监听端口 10009 |
| `chat-api-bot.yml` | 机器人 API 监听端口 10010 |
| `chat-rpc-chat.yml` | 业务 RPC(30300)、验证码策略、LiveKit、**Casdoor 登录**、是否允许注册 |
| `chat-rpc-admin.yml` | 管理 RPC(30200)、token 过期时间、内部 secret |
| `chat-rpc-bot.yml` | 机器人 RPC(30400)、模型请求超时 |

## 生产环境必改项

1. `share.yml` 的 `openIM.secret`：必须等于 OpenIM Server `share.yml.secret`，并换成强随机值。
2. `share.yml` 的 `openIM.adminUserID`：必须等于 OpenIM Server `share.yml.imAdminUser.userIDs` 里的值。
3. `chat-rpc-chat.yml`：
   - `casdoor.enabled`：不启用 Casdoor 登录时设为 `false`；
   - `casdoor.endpoint`：改成浏览器与 Chat 后端都能访问的 Casdoor 地址；
   - `casdoor.clientId` / `clientSecret`：填 Casdoor 应用的凭证；
   - `liveKit.url/key/secret`：音视频通话必填，需与 LiveKit 服务一致。
4. `chat-rpc-chat.yml` 的 `verifyCode.superCode`（默认 `666666`）：正式环境不要保留万能验证码。
5. `chat-rpc-admin.yml` 的 `secret`（默认 `chat123`）：换成强随机值。
6. `chat-rpc-chat.yml` 的 `allowRegister`：不允许自助注册时设为 `false`。
