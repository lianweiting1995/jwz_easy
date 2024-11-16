include hack/hack-cli.mk

.PHONY: docker-up
docker-up:
	docker-compose -f ./docker/docker-compose.yaml up -d && docker system prune -a
.PHONY: docker-down
docker-down:
	docker-compose -f ./docker/docker-compose.yaml down
.PHONY: docker-ls
docker-ls:
	docker-compose -f ./docker/docker-compose.yaml ps