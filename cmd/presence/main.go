package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/cloudwego/kitex/pkg/rpcinfo"
	"github.com/cloudwego/kitex/server"
	etcd "github.com/kitex-contrib/registry-etcd"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"gopkg.in/natefinch/lumberjack.v2"

	presencepb "github.com/novanexus/novanexus/kitex_gen/presence/presenceservice"
	"github.com/novanexus/novanexus/pkg/config"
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
	viper.SetDefault("redis.addr", "127.0.0.1:6379")
	viper.SetDefault("redis.password", "novanexus123")
	viper.SetDefault("server.port", 8886)
	viper.SetDefault("server.listen_addr", "127.0.0.1")
	viper.SetDefault("etcd.endpoints", "127.0.0.1:2379")
	config.OverrideFromEnv(viper.GetViper(), config.CommonEnv())

	log.SetOutput(&lumberjack.Logger{
		Filename:   "logs/presence.log",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     7,
	})

	rdb := redis.NewClient(&redis.Options{
		Addr:     viper.GetString("redis.addr"),
		Password: viper.GetString("redis.password"),
		DB:       0,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Failed to connect Redis: %v", err)
	}
	log.Println("Redis connected")

	presenceHandler := InitPresence(rdb)

	r, err := etcd.NewEtcdRegistry([]string{viper.GetString("etcd.endpoints")})
	if err != nil {
		log.Fatalf("Failed to connect etcd: %v", err)
	}

	addr, _ := net.ResolveTCPAddr("tcp", fmt.Sprintf("%s:%d", viper.GetString("server.listen_addr"), viper.GetInt("server.port")))
	svr := presencepb.NewServer(presenceHandler,
		server.WithServiceAddr(addr),
		server.WithRegistry(r),
		server.WithServerBasicInfo(&rpcinfo.EndpointBasicInfo{
			ServiceName: "presence",
		}),
	)

	go func() {
		log.Printf("Presence Service starting on :%d", viper.GetInt("server.port"))
		if err := svr.Run(); err != nil {
			log.Fatalf("Presence Service failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down Presence Service...")
	svr.Stop()
	rdb.Close()
	log.Println("Presence Service stopped")
}
