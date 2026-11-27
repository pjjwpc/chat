# OpenIM Chat 多二进制运行镜像
#
# 构建上下文必须是仓库根目录（需要 go.mod / cmd/ / pkg/）：
#   docker buildx build --platform linux/amd64 \
#     -f deploy/Dockerfile -t harbor.ktyy.com/medical/openim-chat:<tag> --load .
#
# 设计要点：
#   1. 一个镜像内含全部 Chat 二进制（chat-api / admin-api / bot-api /
#      chat-rpc / admin-rpc / bot-rpc），compose 靠环境变量 BINARY 选择启动哪个。
#   2. CGO_ENABLED=0 静态编译，运行镜像用 alpine，体积小、无 glibc 依赖。
#   3. 配置不固化在镜像里：compose 把 deploy/config 只读挂载到 /app/config。

FROM golang:1.26-alpine AS builder

WORKDIR /src

ENV CGO_ENABLED=0 \
    GOOS=linux

RUN apk add --no-cache git ca-certificates tzdata

# 依赖下载走国内镜像：构建机直连 proxy.golang.org 很慢，GOSUMDB 校验会额外放慢数十倍
# GOTOOLCHAIN=local 禁止 go 自行下载新工具链（离线/受限网络下会卡住）
ENV GOPROXY=https://goproxy.cn,direct \
    GOSUMDB=off \
    GOTOOLCHAIN=local

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN set -eux; \
    mkdir -p /out/bin; \
    for pkg in \
        ./cmd/api/chat-api \
        ./cmd/api/admin-api \
        ./cmd/api/bot-api \
        ./cmd/rpc/chat-rpc \
        ./cmd/rpc/admin-rpc \
        ./cmd/rpc/bot-rpc \
    ; do \
        name="$(basename "$pkg")"; \
        echo ">>> building $name"; \
        go build -trimpath -ldflags "-s -w" -o "/out/bin/$name" "$pkg"; \
    done; \
    ls -lh /out/bin


FROM alpine:3.20

# ca-certificates: 访问 HTTPS（Casdoor、对象存储、邮件等）
# tzdata: 容器内时区 Asia/Shanghai
# bash: 部分运维脚本依赖
RUN apk add --no-cache ca-certificates tzdata bash

ENV TZ=Asia/Shanghai \
    CONFIG_DIR=/app/config \
    LOG_DIR=/app/logs \
    POD_INDEX=0

WORKDIR /app

COPY --from=builder /out/bin /app/bin

COPY deploy/config /app/config
COPY deploy/entrypoint.sh /app/entrypoint.sh

RUN chmod +x /app/entrypoint.sh /app/bin/* \
    && mkdir -p /app/logs

ENV BINARY=""

ENTRYPOINT ["/app/entrypoint.sh"]
