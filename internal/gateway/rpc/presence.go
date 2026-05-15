package rpc

import (
	"context"
	"fmt"
	"time"

	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/pkg/circuitbreak"
	"github.com/cloudwego/kitex/pkg/discovery"
	"github.com/cloudwego/kitex/pkg/rpcinfo"
	presencepb "github.com/novanexus/novanexus/kitex_gen/presence"
	"github.com/novanexus/novanexus/kitex_gen/presence/presenceservice"
)

type PresenceClient struct {
	cli presenceservice.Client
}

func NewPresenceClient(r discovery.Resolver) (*PresenceClient, error) {
	cbs := circuitbreak.NewCBSuite(func(ri rpcinfo.RPCInfo) string {
		return ri.To().ServiceName()
	})
	cli, err := presenceservice.NewClient("presence",
		client.WithResolver(r),
		client.WithCircuitBreaker(cbs),
		client.WithRPCTimeout(2*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("create presence client: %w", err)
	}
	return &PresenceClient{cli: cli}, nil
}

func (c *PresenceClient) Online(ctx context.Context, userID int64) error {
	_, err := c.cli.Online(ctx, &presencepb.OnlineReq{UserId: userID})
	return err
}

func (c *PresenceClient) Offline(ctx context.Context, userID int64) error {
	_, err := c.cli.Offline(ctx, &presencepb.OfflineReq{UserId: userID})
	return err
}

func (c *PresenceClient) GetStatus(ctx context.Context, userID int64) (*presencepb.GetStatusResp, error) {
	return c.cli.GetStatus(ctx, &presencepb.GetStatusReq{UserId: userID})
}

func (c *PresenceClient) BatchGetStatus(ctx context.Context, userIDs []int64) (*presencepb.BatchGetStatusResp, error) {
	return c.cli.BatchGetStatus(ctx, &presencepb.BatchGetStatusReq{UserIds: userIDs})
}
