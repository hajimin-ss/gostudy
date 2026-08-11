1. `apiVersion` 表示该 Kubernetes 资源对象所属的 API 组和版本，决定 Kubernetes 如何解析这个 YAML。

```yaml
apiVersion: apps/v1
kind: Deployment
```

- `v1`：核心 API 组，例如 `Pod`、`Service`、`ConfigMap`
- `apps/v1`：apps API 组的 v1 版本，例如 `Deployment`、`StatefulSet`
- `batch/v1`：例如 `Job`、`CronJob`

不同版本字段可能不同。生产中优先使用稳定版本，如 `apps/v1`，避免已废弃的 beta API。

2. `Pod`、`Deployment`、`Service`：

- `Pod`：Kubernetes 最小调度单位，包含一个或多个紧密协作的容器，共享网络和存储。通常不直接单独创建业务 Pod。
- `Deployment`：管理无状态应用的 Pod 副本，提供声明式发布、扩缩容、滚动更新和故障自愈。
- `Service`：为一组匹配 Label 的 Pod 提供稳定访问地址和负载均衡。因为 Pod IP 会变化，客户端应访问 Service，而不是直接访问 Pod。

常见关系：`Deployment` 创建和维护 Pod，`Service` 通过 Label Selector 将流量转发到这些 Pod。

3. Service 类型：

- `ClusterIP`：默认类型，仅集群内部可访问。适合内部微服务调用。
- `NodePort`：在每台 Node 开一个端口，外部通过 `NodeIP:NodePort` 访问。常用于测试、简单环境或作为 LoadBalancer 的底层能力。
- `LoadBalancer`：由云厂商或 MetalLB 创建外部负载均衡器并分配公网/IP 地址。适合直接暴露公网服务。
- `ExternalName`：通过 DNS CNAME 指向集群外域名，不创建代理和 Endpoint。适合将外部服务以集群内 Service 名称统一引用。

补充：`headless Service` 指 `clusterIP: None`，不分配虚拟 IP，DNS 直接返回后端 Pod IP，常用于 StatefulSet、数据库集群和服务发现。

4. `Ingress` 是什么，和 `Ingress Controller` 的关系：

- `Ingress`：一份路由规则配置，通常定义域名、路径和 TLS。例如把 `api.example.com/v1` 转发到某个 Service。
- `Ingress Controller`：真正读取 Ingress 规则并执行流量转发的软件，例如 NGINX Ingress Controller、Traefik、HAProxy Ingress。

Ingress 本身只是声明，不安装 Controller 不会生效。典型链路：

`客户端 -> Ingress Controller -> Service -> Pod`

Kubernetes 正逐步推荐能力更丰富的 Gateway API，但 Ingress 在存量系统中仍很常见。

5. `PersistentVolume`（PV）和 `PersistentVolumeClaim`（PVC）：

- `PV`：集群级存储资源，代表真实存储能力，例如云盘、NFS、Ceph。
- `PVC`：应用对存储提出的申请，例如“需要 10Gi、可读写一次、某个 StorageClass”。

PVC 会绑定满足条件的 PV，Pod 挂载 PVC 而不是直接依赖具体存储实现。

分成两层是为了职责解耦：

- 运维/平台侧管理底层存储、StorageClass、PV。
- 开发侧只声明容量、访问模式等需求，通过 PVC 使用存储。
- 便于动态供给：PVC 创建后，StorageClass 可以自动创建对应 PV。

6. `accessModes` 常见取值：

- `ReadWriteOnce`（`RWO`）：存储卷可被单个节点以读写方式挂载。注意是“单节点”，同节点多个 Pod 通常可以使用。
- `ReadOnlyMany`（`ROX`）：可被多个节点只读挂载。
- `ReadWriteMany`（`RWX`）：可被多个节点同时读写挂载，常见于 NFS、CephFS。
- `ReadWriteOncePod`（`RWOP`）：只能由单个 Pod 读写挂载，比 RWO 限制更严格，依赖支持它的 CSI 驱动。

面试加分点：`accessModes` 是 PVC 对存储能力的要求，是否真正支持并强制执行取决于底层存储和 CSI 驱动；并不是所有云盘都支持 `RWX`。