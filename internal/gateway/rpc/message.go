package rpc

import (
	"context"
	"fmt"
	"time"

	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/pkg/circuitbreak"
	"github.com/cloudwego/kitex/pkg/discovery"
	"github.com/cloudwego/kitex/pkg/rpcinfo"
	messagepb "github.com/novanexus/novanexus/kitex_gen/message"
	"github.com/novanexus/novanexus/kitex_gen/message/messageservice"
)

type MessageClient struct {
	cli messageservice.Client
}

func NewMessageClient(r discovery.Resolver) (*MessageClient, error) {
	cbs := circuitbreak.NewCBSuite(func(ri rpcinfo.RPCInfo) string {
		return ri.To().ServiceName()
	})
	cli, err := messageservice.NewClient("message",
		client.WithResolver(r),
		client.WithCircuitBreaker(cbs),
		client.WithRPCTimeout(3*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("create message client: %w", err)
	}
	return &MessageClient{cli: cli}, nil
}

func (c *MessageClient) SendMessage(ctx context.Context, fromID, toID int64, chatType, contentType int32, content string) (*messagepb.SendMessageResponse, error) {
	return c.cli.SendMessage(ctx, &messagepb.SendMessageRequest{
		FromId:      fromID,
		ToId:        toID,
		ChatType:    chatType,
		ContentType: contentType,
		Content:     content,
	})
}

func (c *MessageClient) GetHistory(ctx context.Context, userID, peerID int64, chatType int32, beforeTime *int64, limit int32) (*messagepb.GetHistoryResponse, error) {
	return c.cli.GetHistory(ctx, &messagepb.GetHistoryRequest{
		UserId:     userID,
		PeerId:     peerID,
		ChatType:   chatType,
		BeforeTime: beforeTime,
		Limit:      limit,
	})
}

func (c *MessageClient) MarkRead(ctx context.Context, userID int64, msgIDs []int64) (*messagepb.MarkReadResponse, error) {
	return c.cli.MarkRead(ctx, &messagepb.MarkReadRequest{
		UserId:  userID,
		MsgIds:  msgIDs,
	})
}

func (c *MessageClient) GetUnreadCount(ctx context.Context, userID, peerID int64, chatType int32) (*messagepb.GetUnreadCountResponse, error) {
	return c.cli.GetUnreadCount(ctx, &messagepb.GetUnreadCountRequest{
		UserId:   userID,
		PeerId:   peerID,
		ChatType: chatType,
	})
}
