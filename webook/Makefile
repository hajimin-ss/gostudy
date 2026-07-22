.PHONY: docker

IMAGE := flycash/webook:v0.0.1

docker:
	@rm -f webook
	@CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o webook .
	@docker build -t $(IMAGE) .