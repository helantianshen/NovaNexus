package rpc

import (
	"context"
	"fmt"
	"time"

	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/pkg/circuitbreak"
	"github.com/cloudwego/kitex/pkg/discovery"
	"github.com/cloudwego/kitex/pkg/rpcinfo"
	friendpb "github.com/novanexus/novanexus/kitex_gen/friend"
	"github.com/novanexus/novanexus/kitex_gen/friend/friendservice"
)

type FriendClient struct {
	cli friendservice.Client
}

func NewFriendClient(r discovery.Resolver) (*FriendClient, error) {
	cbs := circuitbreak.NewCBSuite(func(ri rpcinfo.RPCInfo) string {
		return ri.To().ServiceName()
	})
	cli, err := friendservice.NewClient("friend",
		client.WithResolver(r),
		client.WithCircuitBreaker(cbs),
		client.WithRPCTimeout(3*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("create friend client: %w", err)
	}
	return &FriendClient{cli: cli}, nil
}

func (c *FriendClient) SendRequest(ctx context.Context, fromID, toID int64, message string) (*friendpb.SendRequestResp, error) {
	return c.cli.SendRequest(ctx, &friendpb.SendRequestReq{
		FromId:  fromID,
		ToId:    toID,
		Message: &message,
	})
}

func (c *FriendClient) HandleRequest(ctx context.Context, userID, requestID int64, action int32) (*friendpb.HandleRequestResp, error) {
	return c.cli.HandleRequest(ctx, &friendpb.HandleRequestReq{
		UserId:    userID,
		RequestId: requestID,
		Action:    action,
	})
}

func (c *FriendClient) DeleteFriend(ctx context.Context, userID, friendID int64) (*friendpb.DeleteFriendResp, error) {
	return c.cli.DeleteFriend(ctx, &friendpb.DeleteFriendReq{
		UserId:   userID,
		FriendId: friendID,
	})
}

func (c *FriendClient) GetFriends(ctx context.Context, userID int64) (*friendpb.GetFriendsResp, error) {
	return c.cli.GetFriends(ctx, &friendpb.GetFriendsReq{UserId: userID})
}

func (c *FriendClient) GetRequests(ctx context.Context, userID int64) (*friendpb.GetRequestsResp, error) {
	return c.cli.GetRequests(ctx, &friendpb.GetRequestsReq{UserId: userID})
}

func (c *FriendClient) SetRemark(ctx context.Context, userID, friendID int64, remark string) (*friendpb.SetRemarkResp, error) {
	return c.cli.SetRemark(ctx, &friendpb.SetRemarkReq{
		UserId:   userID,
		FriendId: friendID,
		Remark:   remark,
	})
}

func (c *FriendClient) BlockUser(ctx context.Context, userID, blockedID int64) (*friendpb.BlockUserResp, error) {
	return c.cli.BlockUser(ctx, &friendpb.BlockUserReq{
		UserId:    userID,
		BlockedId: blockedID,
	})
}

func (c *FriendClient) UnblockUser(ctx context.Context, userID, blockedID int64) (*friendpb.UnblockUserResp, error) {
	return c.cli.UnblockUser(ctx, &friendpb.UnblockUserReq{
		UserId:    userID,
		BlockedId: blockedID,
	})
}

func (c *FriendClient) GetBlockList(ctx context.Context, userID int64) (*friendpb.GetBlockListResp, error) {
	return c.cli.GetBlockList(ctx, &friendpb.GetBlockListReq{UserId: userID})
}
