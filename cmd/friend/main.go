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
	"github.com/spf13/viper"
	"gopkg.in/natefinch/lumberjack.v2"

	"github.com/novanexus/novanexus/internal/friend/service"
	friendpb "github.com/novanexus/novanexus/kitex_gen/friend/friendservice"
	presencepb "github.com/novanexus/novanexus/kitex_gen/presence"
	"github.com/novanexus/novanexus/kitex_gen/presence/presenceservice"
	userpb "github.com/novanexus/novanexus/kitex_gen/user"
	"github.com/novanexus/novanexus/kitex_gen/user/userservice"
	"github.com/novanexus/novanexus/pkg/config"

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
	viper.SetDefault("user.service_addr", "127.0.0.1:8881")
	viper.SetDefault("presence.service_addr", "127.0.0.1:8886")
	viper.SetDefault("server.port", 8883)
	viper.SetDefault("server.listen_addr", "127.0.0.1")
	viper.SetDefault("etcd.endpoints", "127.0.0.1:2379")
	config.OverrideFromEnv(viper.GetViper(), config.CommonEnv())

	log.SetOutput(&lumberjack.Logger{
		Filename:   "logs/friend.log",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     7,
	})

	db, err := sqlx.Connect("mysql", viper.GetString("mysql.dsn"))
	if err != nil {
		log.Fatalf("Failed to connect MySQL: %v", err)
	}
	db.SetMaxOpenConns(50)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	log.Println("MySQL connected")

	// User RPC 客户端（查询用户昵称头像，替代直查 users 表）
	userRawCli, err := userservice.NewClient("user",
		client.WithHostPorts(viper.GetString("user.service_addr")),
		client.WithRPCTimeout(2*time.Second),
	)
	if err != nil {
		log.Fatalf("Failed to create user RPC client: %v", err)
	}
	userCli := &userAdapter{cli: userRawCli}

	// Presence RPC 客户端（在线状态查询）
	presenceRawCli, err := presenceservice.NewClient("presence",
		client.WithHostPorts(viper.GetString("presence.service_addr")),
		client.WithRPCTimeout(2*time.Second),
	)
	if err != nil {
		log.Fatalf("Failed to create presence RPC client: %v", err)
	}
	presenceCli := &presenceAdapter{cli: presenceRawCli}

	friendHandler := InitFriend(db, userCli, presenceCli)

	r, err := etcd.NewEtcdRegistry([]string{viper.GetString("etcd.endpoints")})
	if err != nil {
		log.Fatalf("Failed to connect etcd: %v", err)
	}

	addr, _ := net.ResolveTCPAddr("tcp", fmt.Sprintf("%s:%d", viper.GetString("server.listen_addr"), viper.GetInt("server.port")))
	svr := friendpb.NewServer(friendHandler,
		server.WithServiceAddr(addr),
		server.WithRegistry(r),
		server.WithServerBasicInfo(&rpcinfo.EndpointBasicInfo{
			ServiceName: "friend",
		}),
	)

	go func() {
		log.Printf("Friend Service starting on :%d", viper.GetInt("server.port"))
		if err := svr.Run(); err != nil {
			log.Fatalf("Friend Service failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down Friend Service...")
	svr.Stop()
	db.Close()
	log.Println("Friend Service stopped")
}

// presenceAdapter 将 Kitex 生成的 Presence 客户端适配为 service.PresenceClient 接口。
type presenceAdapter struct {
	cli presenceservice.Client
}

func (a *presenceAdapter) BatchGetStatus(ctx context.Context, userIDs []int64) (map[int64]bool, error) {
	resp, err := a.cli.BatchGetStatus(ctx, &presencepb.BatchGetStatusReq{UserIds: userIDs})
	if err != nil {
		return nil, err
	}
	return resp.Statuses, nil
}

// userAdapter 将 Kitex 生成的 User 客户端适配为 service.UserClient 接口。
type userAdapter struct {
	cli userservice.Client
}

func (a *userAdapter) BatchGetUserInfo(ctx context.Context, userIDs []int64) (map[int64]service.UserBrief, error) {
	resp, err := a.cli.BatchGetUserInfo(ctx, &userpb.BatchGetUserInfoRequest{UserIds: userIDs})
	if err != nil {
		return nil, err
	}
	result := make(map[int64]service.UserBrief, len(resp.GetUsers()))
	for _, u := range resp.GetUsers() {
		result[u.UserId] = service.UserBrief{
			Nickname: u.Nickname,
			Avatar:   u.Avatar,
		}
	}
	return result, nil
}
