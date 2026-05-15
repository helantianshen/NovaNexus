package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/pkg/rpcinfo"
	"github.com/cloudwego/kitex/server"
	"github.com/jmoiron/sqlx"
	etcd "github.com/kitex-contrib/registry-etcd"
	friendpb "github.com/novanexus/novanexus/kitex_gen/friend"
	"github.com/novanexus/novanexus/kitex_gen/friend/friendservice"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"gopkg.in/natefinch/lumberjack.v2"

	messagepb "github.com/novanexus/novanexus/kitex_gen/message/messageservice"
	"github.com/novanexus/novanexus/pkg/config"
	"github.com/novanexus/novanexus/pkg/mq"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AutomaticEnv()
	viper.SetEnvPrefix("NN")

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("WARN: config file not found, using defaults: %v", err)
	}
	viper.SetDefault("mysql.dsn", "novanexus:novanexus123@tcp(127.0.0.1:13306)/novanexus?charset=utf8mb4&parseTime=true&loc=UTC")
	viper.SetDefault("friend.service_addr", "127.0.0.1:8883")
	viper.SetDefault("redis.addr", "127.0.0.1:6379")
	viper.SetDefault("redis.password", "novanexus123")
	viper.SetDefault("server.port", 8882)
	viper.SetDefault("server.listen_addr", "127.0.0.1")
	viper.SetDefault("etcd.endpoints", "127.0.0.1:2379")
	viper.SetDefault("rabbitmq.uri", "amqp://novanexus:novanexus123@127.0.0.1:5672/")
	config.OverrideFromEnv(viper.GetViper(), config.CommonEnv())

	log.SetOutput(&lumberjack.Logger{
		Filename:   "logs/message.log",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     7,
	})

	// MySQL
	db, err := sqlx.Connect("mysql", viper.GetString("mysql.dsn"))
	if err != nil {
		log.Fatalf("Failed to connect MySQL: %v", err)
	}
	db.SetMaxOpenConns(50)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	log.Println("MySQL connected")

	// Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     viper.GetString("redis.addr"),
		Password: viper.GetString("redis.password"),
		DB:       0,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Failed to connect Redis: %v", err)
	}
	log.Println("Redis connected")

	// Friend RPC 客户端（黑名单检查）
	friendRawCli, err := friendservice.NewClient("friend",
		client.WithHostPorts(viper.GetString("friend.service_addr")),
		client.WithRPCTimeout(2*time.Second),
	)
	if err != nil {
		log.Fatalf("Failed to create friend RPC client: %v", err)
	}
	blockChecker := &blockAdapter{cli: friendRawCli}

	// RabbitMQ 客户端（消息发送后发布到 MQ，供推送消费）
	mqClient, err := mq.NewClient(viper.GetString("rabbitmq.uri"))
	if err != nil {
		log.Printf("WARN: RabbitMQ 连接失败，消息将不会发布到 MQ: %v", err)
	} else {
		if err := mqClient.Setup(); err != nil {
			log.Printf("WARN: MQ 拓扑初始化失败: %v", err)
		}
		defer mqClient.Close()
	}

	msgHandler := InitMessage(db, rdb, blockChecker, mqClient)

	r, err := etcd.NewEtcdRegistry([]string{viper.GetString("etcd.endpoints")})
	if err != nil {
		log.Fatalf("Failed to connect etcd: %v", err)
	}

	addr, _ := net.ResolveTCPAddr("tcp", fmt.Sprintf("%s:%d", viper.GetString("server.listen_addr"), viper.GetInt("server.port")))
	svr := messagepb.NewServer(msgHandler,
		server.WithServiceAddr(addr),
		server.WithRegistry(r),
		server.WithServerBasicInfo(&rpcinfo.EndpointBasicInfo{
			ServiceName: "message",
		}),
	)

	go func() {
		log.Printf("Message Service starting on :%d", viper.GetInt("server.port"))
		if err := svr.Run(); err != nil {
			log.Fatalf("Message Service failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down Message Service...")
	svr.Stop()
	db.Close()
	rdb.Close()
	log.Println("Message Service stopped")
}

// blockAdapter 将 Kitex 生成的 Friend 客户端适配为 service.BlockChecker 接口。
type blockAdapter struct {
	cli friendservice.Client
}

func (a *blockAdapter) CheckBlocked(ctx context.Context, fromID, toID int64) (bool, error) {
	resp, err := a.cli.CheckBlocked(ctx, &friendpb.CheckBlockedReq{FromId: fromID, ToId: toID})
	if err != nil {
		return false, err
	}
	return resp.IsBlocked, nil
}
