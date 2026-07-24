# gostudy
重新编译并构建 flycash/webook-live:v0.0.1
make docker

重新应用 Webook Deployment
kubectl apply -f k8s-webook-deployment.yaml

强制 Webook Pod 使用刚构建的新镜像
kubectl rollout restart deployment/webook-live
等待滚动更新完成
kubectl rollout status deployment/webook-live --timeout=120s

查看状态和日志
kubectl get pods -l app=webook-live -o wide
kubectl logs -f deployment/webook-live