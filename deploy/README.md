# OpenIM Chat 容器化部署

一个镜像打包全部 Chat 二进制，`docker-compose.yaml` 编排 6 个服务，复用 OpenIM Server 的基础设施。

## 目录结构

```
deploy/
├── Dockerfile            # 多阶段构建：golang:1.26-alpine → alpine:3.20
├── entrypoint.sh         # 通用入口：BINARY=xxx → /app/bin/xxx -i POD_INDEX -c /app/config
├── docker-compose.yaml   # 6 个 Chat 服务（chat/admin/bot 的 api 与 rpc）
├── .env.example          # 镜像 tag / 端口变量示例
└── config/               # 配置示例（带中文注释），只读挂载到 /app/config
```

## 1. 构建镜像（linux/amd64）

构建上下文必须是**仓库根目录**：

```bash
cd <chat 仓库根>
docker buildx build --platform linux/amd64 \
  -f deploy/Dockerfile \
  -t harbor.ktyy.com/medical/openim-chat:v1.0.0 \
  --load .
```

> Harbor 的 token realm 是 http，`buildx --push` 会失败；必须 `--load` 后再 `docker push`：

```bash
docker push harbor.ktyy.com/medical/openim-chat:v1.0.0
```

## 2. 启动

```bash
cd deploy
cp .env.example .env          # 可选
docker compose up -d
docker compose ps
```

**前置条件**：OpenIM Server 的编排已在同一台机器启动，且 docker 网络 `openim` 已存在
（`docker network ls | grep openim`）。Chat 的 compose 以 `external: true` 引用该网络。

启动顺序：

```bash
# 1) 先起 OpenIM Server
cd <open-im-server>/deploy && docker compose up -d
# 2) 等 openim-api 可用后再起 Chat
cd <chat>/deploy && docker compose up -d
```

## 3. 验证

```bash
# chat-api 是否活着（无 operationID 会返回 ArgsError，属预期，说明 HTTP 层已就绪）
curl -s -X POST http://127.0.0.1:10008/account/login \
  -H 'Content-Type: application/json' -d '{}'
# 期望 HTTP 200 + {"errCode":1001,...}

# 带 operationID 的正式探针
curl -s -X POST http://127.0.0.1:10008/account/login \
  -H 'Content-Type: application/json' -H 'operationID: check-1' -d '{}'

docker compose logs -f chat-api
docker compose logs -f chat-rpc
```

## 4. 端口

| 服务 | 容器端口 | 宿主机默认 | 用途 |
|---|---|---|---|
| chat-api | 10008 | 10008 | 客户端业务接口（登录/用户/好友/RTC/Casdoor） |
| admin-api | 10009 | 10009 | 管理后台接口 |
| bot-api | 10010 | 10010 | 机器人/开放接口 |
| chat-rpc | 30300 | 不映射 | 业务 RPC，仅 etcd 内部发现 |
| admin-rpc | 30200 | 不映射 | 管理 RPC |
| bot-rpc | 30400 | 不映射 | 机器人 RPC |

## 5. 依赖关系

| Chat 依赖 | 来源 |
|---|---|
| etcd | OpenIM Server 编排里的 `etcd:2379`（必须同一个，否则服务发现失效） |
| MongoDB | `mongo:27017`，库 `openim_v3`，账号 `openIM/CHANGE_ME_MONGODB_PASSWORD` |
| Redis | `redis:6379`，密码 `CHANGE_ME_REDIS_PASSWORD` |
| OpenIM API | `http://openim-api:10002`（`share.yml.openIM.apiURL`） |
| Casdoor（可选） | `chat-rpc-chat.yml` 的 `casdoor.endpoint`，需外部可访问 |
| LiveKit（可选） | `chat-rpc-chat.yml` 的 `liveKit.url`，音视频通话才需要 |

`share.yml` 的 `openIM.secret` 必须与 OpenIM Server 的 `share.yml.secret` 一致，
否则 Chat 拿不到 OpenIM 管理员 token，登录会失败。

## 6. 排错

| 现象 | 排查方向 |
|---|---|
| 启动报 etcd 连接失败 | `config/discovery.yml` 地址应为 `etcd:2379`；OpenIM 栈是否已起 |
| 登录报 `openIM secret` 相关错误 | 两边 `share.yml` 的 `secret` / `adminUserID` 不一致 |
| `10010 address already in use` | 宿主机 10010 被占用（如本地 envoy），改 `BOT_API_PORT` 或停掉占用进程 |
| Casdoor 登录返回空 url | `casdoor.enabled` 是否为 true、`clientId` 是否为空 |
| Casdoor 授权页打不开 | `casdoor.endpoint` 是否为浏览器可访问地址（不能是容器内 localhost） |
| 音视频取 token 失败 | `liveKit.url/key/secret` 是否正确、LiveKit 是否可达 |
