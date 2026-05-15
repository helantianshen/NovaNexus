package config

import (
	"os"

	"github.com/spf13/viper"
)

// OverrideFromEnv 用环境变量覆盖 Viper 默认值，解决 Viper v1.21+ 中 SetDefault 优先级过高的问题。
// envMap 的 key 为 Viper 配置键，value 为环境变量名。
func OverrideFromEnv(v *viper.Viper, envMap map[string]string) {
	for key, envVar := range envMap {
		if val := os.Getenv(envVar); val != "" {
			v.Set(key, val)
		}
	}
}

// CommonEnv 返回所有服务共用的环境变量映射。
func CommonEnv() map[string]string {
	return map[string]string{
		"redis.addr":        "NN_REDIS_ADDR",
		"redis.password":    "NN_REDIS_PASSWORD",
		"etcd.endpoints":    "NN_ETCD_ENDPOINTS",
		"server.port":       "NN_SERVER_PORT",
		"server.listen_addr": "NN_SERVER_LISTEN_ADDR",
		"rabbitmq.uri":      "NN_RABBITMQ_URI",
		"mysql.dsn":         "NN_MYSQL_DSN",
		"jwt.secret":        "NN_JWT_SECRET",
		"jwt.access_expire": "NN_JWT_ACCESS_EXPIRE",
		"jwt.refresh_expire": "NN_JWT_REFRESH_EXPIRE",
		"user.service_addr":  "NN_USER_SERVICE_ADDR",
		"presence.service_addr": "NN_PRESENCE_SERVICE_ADDR",
		"friend.service_addr":   "NN_FRIEND_SERVICE_ADDR",
		"ratelimit.qps":       "NN_RATELIMIT_QPS",
		"rustfs.endpoint":    "NN_RUSTFS_ENDPOINT",
		"rustfs.access_key":  "NN_RUSTFS_ACCESS_KEY",
		"rustfs.secret_key":  "NN_RUSTFS_SECRET_KEY",
		"rustfs.bucket":       "NN_RUSTFS_BUCKET",
	}
}
