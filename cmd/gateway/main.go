package main

import (
	"bytes"
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/common/expfmt"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	etcd "github.com/kitex-contrib/registry-etcd"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"gopkg.in/natefinch/lumberjack.v2"

	gwMiddleware "github.com/novanexus/novanexus/internal/gateway/middleware"
	"github.com/novanexus/novanexus/internal/gateway/handler"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/novanexus/novanexus/pkg/auth"
	"github.com/novanexus/novanexus/pkg/config"
	_ "github.com/novanexus/novanexus/pkg/metrics"
	"github.com/novanexus/novanexus/pkg/mq"
	"github.com/novanexus/novanexus/pkg/objectstorage"
	"github.com/novanexus/novanexus/pkg/tracing"
)

func main() {
	viper.SetConfigName("gateway")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AutomaticEnv()
	viper.SetEnvPrefix("NN")

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("WARN: gateway config file not found, using defaults: %v", err)
	}

	viper.SetDefault("server.port", 8080)
	viper.SetDefault("etcd.endpoints", "127.0.0.1:2379")
	viper.SetDefault("redis.addr", "127.0.0.1:6379")
	viper.SetDefault("redis.password", "novanexus123")
	viper.SetDefault("jwt.secret", "novanexus-jwt-secret-change-in-production")
	viper.SetDefault("jwt.access_expire", "2h")
	viper.SetDefault("jwt.refresh_expire", "168h")
	viper.SetDefault("ratelimit.qps", 1000)
	viper.SetDefault("rabbitmq.uri", "amqp://novanexus:novanexus123@127.0.0.1:5672/")
	viper.SetDefault("rustfs.endpoint", "127.0.0.1:9000")
	viper.SetDefault("rustfs.access_key", "rustfsadmin")
	viper.SetDefault("rustfs.secret_key", "easeek_secret")
	viper.SetDefault("rustfs.bucket", "novanexus")
	viper.SetDefault("rustfs.use_ssl", false)
	config.OverrideFromEnv(viper.GetViper(), config.CommonEnv())

	log.SetOutput(&lumberjack.Logger{
		Filename:   "logs/gateway.log",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     7,
	})

	// OpenTelemetry 初始化
	if err := tracing.Init("gateway"); err != nil {
		log.Printf("WARN: Failed to init tracing: %v", err)
	}

	accessExpire, _ := time.ParseDuration(viper.GetString("jwt.access_expire"))
	refreshExpire, _ := time.ParseDuration(viper.GetString("jwt.refresh_expire"))
	tokenMgr := auth.NewTokenManager(viper.GetString("jwt.secret"), accessExpire, refreshExpire)

	// etcd 服务发现
	etcdResolver, err := etcd.NewEtcdResolver([]string{viper.GetString("etcd.endpoints")})
	if err != nil {
		log.Fatalf("Failed to create etcd resolver: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     viper.GetString("redis.addr"),
		Password: viper.GetString("redis.password"),
		DB:       0,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Failed to connect Redis: %v", err)
	}
	log.Println("Redis connected")

	// Wire 编译期依赖注入
	deps, err := InitGateway(etcdResolver, rdb, tokenMgr)
	if err != nil {
		log.Fatalf("Failed to init gateway deps: %v", err)
	}

	// WebSocket 回调：ACK → 标记已读
	deps.Hub.SetAckHandler(func(userID int64, msgIDs []int64) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if _, err := deps.MessageCli.MarkRead(ctx, userID, msgIDs); err != nil {
			log.Printf("[ACK] 标记已读失败: %v", err)
		}
	})
	// WebSocket 回调：在线状态变更
	deps.Hub.SetPresenceHandler(func(userID int64, online bool) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if online {
			deps.PresenceCli.Online(ctx, userID)
		} else {
			deps.PresenceCli.Offline(ctx, userID)
		}
	})

	// RabbitMQ 消费者：从 MQ 接收消息并推送到 WebSocket
	if mqClient, err := mq.NewClient(viper.GetString("rabbitmq.uri")); err != nil {
		log.Printf("WARN: RabbitMQ 连接失败，消息推送将仅依赖 RPC 同步: %v", err)
	} else {
		if err := mqClient.Setup(); err != nil {
			log.Printf("WARN: MQ 拓扑初始化失败: %v", err)
		} else {
			deliveries, err := mqClient.Consume(mq.QueuePush, "gateway-consumer")
			if err != nil {
				log.Printf("WARN: MQ 消费启动失败: %v", err)
			} else {
				deps.Hub.StartMQConsumer(deliveries)
				log.Println("[MQ] Gateway 消息队列消费者已启动")
			}
		}
	}

	userHandler := deps.UserHandler
	msgHandler := deps.MessageHandler
	friendHandler := deps.FriendHandler
	groupHandler := deps.GroupHandler
	wsHandler := deps.WsHandler

	// RustFS 对象存储（图片上传）
	storageCli, err := objectstorage.NewClient(
		viper.GetString("rustfs.endpoint"),
		viper.GetString("rustfs.access_key"),
		viper.GetString("rustfs.secret_key"),
		viper.GetString("rustfs.bucket"),
		viper.GetBool("rustfs.use_ssl"),
	)
	if err != nil {
		log.Printf("WARN: RustFS 连接失败，图片上传不可用: %v", err)
	}
	uploadHandler := handler.NewUploadHandler(storageCli)

	h := server.Default(
		server.WithHostPorts(":8080"),
		server.WithHandleMethodNotAllowed(true),
	)

	// Public routes (tracing + metrics)
	h.POST("/api/v1/users/register", gwMiddleware.Tracing(), gwMiddleware.Metrics(), userHandler.Register)
	h.POST("/api/v1/users/login", gwMiddleware.Tracing(), gwMiddleware.Metrics(), userHandler.Login)
	h.POST("/api/v1/users/refresh", gwMiddleware.Tracing(), gwMiddleware.Metrics(), userHandler.RefreshToken)

	// WebSocket (auth via query param, handled inside wsHandler)
	h.GET("/ws", wsHandler.Handle)

	// Protected routes (tracing + metrics + auth + rate limit)
	protected := h.Group("/api/v1",
		gwMiddleware.Tracing(),
		gwMiddleware.Metrics(),
		gwMiddleware.JWTAuth(tokenMgr, deps.UserCli),
		gwMiddleware.RateLimit(viper.GetInt("ratelimit.qps")),
	)
	protected.GET("/users/:user_id", userHandler.GetUser)
	protected.PUT("/users/profile", userHandler.UpdateUser)
	protected.POST("/messages/send", msgHandler.SendMessage)
	protected.GET("/messages/history", msgHandler.GetHistory)
	protected.POST("/messages/mark_read", msgHandler.MarkRead)
	protected.GET("/messages/unread", msgHandler.GetUnreadCount)
	// 好友
	protected.POST("/friends/request", friendHandler.SendRequest)
	protected.PUT("/friends/request", friendHandler.HandleRequest)
	protected.DELETE("/friends/:friend_id", friendHandler.DeleteFriend)
	protected.GET("/friends", friendHandler.GetFriends)
	protected.GET("/friends/requests", friendHandler.GetRequests)
	protected.PUT("/friends/:friend_id/remark", friendHandler.SetRemark)
	protected.POST("/friends/block", friendHandler.BlockUser)
	protected.DELETE("/friends/block/:blocked_id", friendHandler.UnblockUser)
	protected.GET("/friends/blocks", friendHandler.GetBlockList)
	// 群组
	protected.POST("/groups", groupHandler.CreateGroup)
	protected.DELETE("/groups/:group_id", groupHandler.DissolveGroup)
	protected.POST("/groups/:group_id/join", groupHandler.JoinGroup)
	protected.POST("/groups/:group_id/leave", groupHandler.LeaveGroup)
	protected.DELETE("/groups/:group_id/members/:member_id", groupHandler.KickMember)
	protected.GET("/groups/:group_id", groupHandler.GetGroupInfo)
	protected.GET("/groups/:group_id/members", groupHandler.GetMembers)
	protected.GET("/groups/mine", groupHandler.GetUserGroups)
	protected.PUT("/groups/:group_id/announcement", groupHandler.SetAnnouncement)
	protected.PUT("/groups/:group_id/members/:member_id/role", groupHandler.SetRole)
	// 文件上传/下载（图片 / RustFS 对象存储）
	if storageCli != nil {
		protected.POST("/files/upload", uploadHandler.UploadImage)
	}
	h.GET("/api/v1/files/*filepath", uploadHandler.Download)

	h.GET("/metrics", func(ctx context.Context, c *app.RequestContext) {
		mfs, _ := prometheus.DefaultGatherer.Gather()
		var buf bytes.Buffer
		enc := expfmt.NewEncoder(&buf, expfmt.NewFormat(expfmt.TypeTextPlain))
		for _, mf := range mfs {
			_ = enc.Encode(mf)
		}
		c.String(200, buf.String())
	})

	h.GET("/health", func(ctx context.Context, c *app.RequestContext) {
		c.String(200, "ok")
	})

	go func() {
		log.Println("API Gateway starting on :8080")
		h.Spin()
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down API Gateway...")
	h.Shutdown(context.Background())
	tracing.Shutdown(context.Background())
	log.Println("API Gateway stopped")
}
