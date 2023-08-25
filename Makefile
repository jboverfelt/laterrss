all: build

build:
	go build

push:
	KO_DOCKER_REPO="registry.fly.io/laterrss" ko build --bare --platform "linux/amd64" .

deploy:
	fly deploy

.PHONY: build push deploy
