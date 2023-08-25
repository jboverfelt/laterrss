all: build

build:
	go build

push:
	ko build --bare .

deploy:
	fly deploy

.PHONY: build push deploy
