.PHONY: docker

IMAGE := flycash/webook-live:v0.0.1

docker:
	@rm -f webook
	# Docker/K8s 镜像必须使用 k8s 构建标签，选择 config/k8s.go。
	# 不加 -tags k8s 时，config.Config 不会被编译进来。
	@CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -tags k8s -o webook .
	@docker rmi -f $(IMAGE)
	@docker build -t $(IMAGE) .
