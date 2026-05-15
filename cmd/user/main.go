package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cloudwego/kitex/pkg/rpcinfo"
	"github.com/cloudwego/kitex/server"
	etcd "github.com/kitex-contrib/registry-etcd"
	"github.com/jmoiron/sqlx"
	"github.com/spf13/viper"
	"gopkg.in/natefinch/lumberjack.v2"

	userpb "github.com/novanexus/novanexus/kitex_gen/user/userservice"
	"github.com/novanexus/novanexus/pkg/auth"
	"github.com/novanexus/novanexus/pkg/config"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	// Load config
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
	viper.SetDefault("redis.addr", "127.0.0.1:6379")
	viper.SetDefault("redis.password", "novanexus123")
	viper.SetDefault("jwt.secret", "novanexus-jwt-secret-change-in-production")
	viper.SetDefault("jwt.access_expire", "2h")
	viper.SetDefault("jwt.refresh_expire", "168h")
	viper.SetDefault("server.port", 8881)
	viper.SetDefault("server.listen_addr", "127.0.0.1")
	viper.SetDefault("etcd.endpoints", "127.0.0.1:2379")
	config.OverrideFromEnv(viper.GetViper(), config.CommonEnv())

	// Logger
	log.SetOutput(&lumberjack.Logger{
		Filename:   "logs/user.log",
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

	// Token Manager
	accessExpire, _ := time.ParseDuration(viper.GetString("jwt.access_expire"))
	refreshExpire, _ := time.ParseDuration(viper.GetString("jwt.refresh_expire"))
	tokenMgr := auth.NewTokenManager(viper.GetString("jwt.secret"), accessExpire, refreshExpire)

	userHandler := InitUser(db, tokenMgr)

	// etcd registry
	r, err := etcd.NewEtcdRegistry([]string{viper.GetString("etcd.endpoints")})
	if err != nil {
		log.Fatalf("Failed to connect etcd: %v", err)
	}

	addr, _ := net.ResolveTCPAddr("tcp", fmt.Sprintf("%s:%d", viper.GetString("server.listen_addr"), viper.GetInt("server.port")))
	svr := userpb.NewServer(userHandler,
		server.WithServiceAddr(addr),
		server.WithRegistry(r),
		server.WithServerBasicInfo(&rpcinfo.EndpointBasicInfo{
			ServiceName: "user",
		}),
	)

	go func() {
		log.Printf("User Service starting on :%d", viper.GetInt("server.port"))
		if err := svr.Run(); err != nil {
			log.Fatalf("User Service failed: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down User Service...")
	svr.Stop()
	db.Close()
	log.Println("User Service stopped")
}
