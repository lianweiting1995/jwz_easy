#!/bin/sh

# 定义容器名称和镜像
CONTAINER_NAME="jwz_easy_service"
IMAGE_NAME="10.0.1.242:5000/jwz_easy:latest"
MOUNT_SRC="/opt/jwz_dev"
MOUNT_DEST="/opt/jwz"

# 检查容器是否存在
if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "Container '${CONTAINER_NAME}' exists. Removing it..."
    docker rm -f "${CONTAINER_NAME}"
fi

# 拉取镜像
docker pull ${IMAGE_NAME}

# 启动新的容器，并挂载文件
echo "Starting a new container '${CONTAINER_NAME}'..."
docker run -d \
    --name "${CONTAINER_NAME}" \
    -v "${MOUNT_SRC}:${MOUNT_DEST}" \
    -p "1235:8010" \
    "${IMAGE_NAME}"