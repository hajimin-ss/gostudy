//go:build !k8s

package config

var Config = config{
	DB: DBConfig{
		// 本地运行 Webook 时，MySQL 由 docker-compose 暴露到宿主机的 13316 端口。
		// GORM MySQL DSN 格式：
		// 用户名:密码@tcp(主机:端口)/数据库名?参数
		DSN: "root:root@tcp(127.0.0.1:13316)/webook?charset=utf8mb4&parseTime=True&loc=Local",
	},
	Redis: RedisConfig{
		// 本地运行 Webook 时，Redis 由 docker-compose 暴露到宿主机的 6379 端口。
		Addr: "localhost:6379",
	},
}
