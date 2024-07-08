ROOT_DIR    = $(shell pwd)
NAMESPACE   = "default"
DEPLOY_NAME = "api-template"
DOCKER_NAME = "api-template"

include ../../hack/hack.mk

# 建立路由
.PHONY: ctrl
ctrl:
	@gf gen ctrl && gf gen ctrl -s admin -d internal/controller/admin

# 建立一个绕过5秒盾Cloudflare和DDoS-GUARD的容器
.PHONY: flar
flar:
	@docker run -d --name=flaresolverr -p 8191:8191 -e LOG_LEVEL=info --restart unless-stopped ghcr.io/flaresolverr/flaresolverr:latest

# 清理goFund缓存
.PHONY: gf-clean
gf-clean:
	@go run main.go goFund -con=clean

# 创建goFund缓存
.PHONY: gf-create
gf-create:
	@go run main.go goFund -con=init

# 更新goFund缓存
.PHONY: gf-update
gf-update:
	@make gf-clean
	@make gf-create
