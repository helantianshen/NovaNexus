package rpc

import (
	"context"
	"fmt"
	"time"

	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/pkg/circuitbreak"
	"github.com/cloudwego/kitex/pkg/discovery"
	"github.com/cloudwego/kitex/pkg/rpcinfo"
	grouppb "github.com/novanexus/novanexus/kitex_gen/group"
	"github.com/novanexus/novanexus/kitex_gen/group/groupservice"
)

type GroupClient struct {
	cli groupservice.Client
}

func NewGroupClient(r discovery.Resolver) (*GroupClient, error) {
	cbs := circuitbreak.NewCBSuite(func(ri rpcinfo.RPCInfo) string {
		return ri.To().ServiceName()
	})
	cli, err := groupservice.NewClient("group",
		client.WithResolver(r),
		client.WithCircuitBreaker(cbs),
		client.WithRPCTimeout(3*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("create group client: %w", err)
	}
	return &GroupClient{cli: cli}, nil
}

func (c *GroupClient) CreateGroup(ctx context.Context, ownerID int64, name, avatar string, groupType int32) (*grouppb.CreateGroupResp, error) {
	return c.cli.CreateGroup(ctx, &grouppb.CreateGroupReq{
		OwnerId: ownerID, Name: name, Avatar: &avatar, Type: &groupType,
	})
}
func (c *GroupClient) DissolveGroup(ctx context.Context, userID, groupID int64) (*grouppb.DissolveGroupResp, error) {
	return c.cli.DissolveGroup(ctx, &grouppb.DissolveGroupReq{UserId: userID, GroupId: groupID})
}
func (c *GroupClient) JoinGroup(ctx context.Context, userID, groupID int64) (*grouppb.JoinGroupResp, error) {
	return c.cli.JoinGroup(ctx, &grouppb.JoinGroupReq{UserId: userID, GroupId: groupID})
}
func (c *GroupClient) LeaveGroup(ctx context.Context, userID, groupID int64) (*grouppb.LeaveGroupResp, error) {
	return c.cli.LeaveGroup(ctx, &grouppb.LeaveGroupReq{UserId: userID, GroupId: groupID})
}
func (c *GroupClient) KickMember(ctx context.Context, operatorID, groupID, memberID int64) (*grouppb.KickMemberResp, error) {
	return c.cli.KickMember(ctx, &grouppb.KickMemberReq{OperatorId: operatorID, GroupId: groupID, MemberId: memberID})
}
func (c *GroupClient) GetGroupInfo(ctx context.Context, groupID int64) (*grouppb.GetGroupInfoResp, error) {
	return c.cli.GetGroupInfo(ctx, &grouppb.GetGroupInfoReq{GroupId: groupID})
}
func (c *GroupClient) GetMembers(ctx context.Context, groupID int64) (*grouppb.GetMembersResp, error) {
	return c.cli.GetMembers(ctx, &grouppb.GetMembersReq{GroupId: groupID})
}
func (c *GroupClient) GetUserGroups(ctx context.Context, userID int64) (*grouppb.GetUserGroupsResp, error) {
	return c.cli.GetUserGroups(ctx, &grouppb.GetUserGroupsReq{UserId: userID})
}
func (c *GroupClient) SetAnnouncement(ctx context.Context, userID, groupID int64, announcement string) (*grouppb.SetAnnouncementResp, error) {
	return c.cli.SetAnnouncement(ctx, &grouppb.SetAnnouncementReq{UserId: userID, GroupId: groupID, Announcement: announcement})
}
func (c *GroupClient) SetRole(ctx context.Context, operatorID, groupID, memberID int64, role int32) (*grouppb.SetRoleResp, error) {
	return c.cli.SetRole(ctx, &grouppb.SetRoleReq{OperatorId: operatorID, GroupId: groupID, MemberId: memberID, Role: role})
}
