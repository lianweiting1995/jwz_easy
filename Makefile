include hack/hack-cli.mk

.PHONY: docker-up
docker-up:
	docker-compose -f ./docker/docker-compose.yaml up

.PHONY: docker-down
docker-down:
	docker-compose -f ./docker/docker-compose.yaml down