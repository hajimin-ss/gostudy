//go:build k8s

package config

var Config = config{
	DB: DBConfig{
		// Webook 在 K8s Pod 内运行时，通过 Kubernetes Service 访问 MySQL。
		// 这里使用 Service 名称和 Service port，不使用 NodePort 30002。
		// webook-live-mysql:13309 -> MySQL Pod:3306
		DSN: "root:root@tcp(webook-live-mysql:13309)/webook?charset=utf8mb4&parseTime=True&loc=Local",
	},
	Redis: RedisConfig{
		// Webook 在 K8s Pod 内运行时，通过 Redis Service 的集群内端口访问 Redis。
		// webook-live-redis:11479 -> Redis Pod:6379
		Addr: "webook-live-redis:11479",
	},
}
