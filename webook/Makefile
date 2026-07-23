.PHONY: docker

IMAGE := flycash/webook-live:v0.0.1

docker:
	@rm -f webook
	@CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o webook .
	@docker rmi -f $(IMAGE)
	@docker build -t $(IMAGE) .
