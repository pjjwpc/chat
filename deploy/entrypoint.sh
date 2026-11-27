#!/bin/sh
# OpenIM Chat 通用启动入口
#
# 环境变量：
#   BINARY      必填，/app/bin 下的二进制名：chat-api / admin-api / bot-api /
#               chat-rpc / admin-rpc / bot-rpc
#   CONFIG_DIR  配置目录，默认 /app/config
#   POD_INDEX   进程序号，对应 chat 的 -i 参数，默认 0
#   LOG_DIR     日志目录，默认 /app/logs
set -eu

if [ -z "${BINARY:-}" ]; then
    echo "[entrypoint] 环境变量 BINARY 未设置，可选值：" >&2
    ls -1 /app/bin >&2
    exit 1
fi

if [ ! -x "/app/bin/${BINARY}" ]; then
    echo "[entrypoint] 二进制不存在或不可执行: /app/bin/${BINARY}" >&2
    ls -1 /app/bin >&2
    exit 1
fi

config_dir="${CONFIG_DIR:-/app/config}"
if [ ! -d "${config_dir}" ]; then
    echo "[entrypoint] 配置目录不存在: ${config_dir}" >&2
    exit 1
fi

mkdir -p "${LOG_DIR:-/app/logs}"

echo "[entrypoint] start ${BINARY} index=${POD_INDEX:-0} config=${config_dir}"
exec "/app/bin/${BINARY}" -i "${POD_INDEX:-0}" -c "${config_dir}"
