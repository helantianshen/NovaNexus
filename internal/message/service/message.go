package service

import (
	"context"
	"time"

	"github.com/bytedance/sonic"
	"github.com/novanexus/novanexus/internal/message/model"
	"github.com/novanexus/novanexus/internal/message/repo"
	"github.com/novanexus/novanexus/pkg/mq"
)

// BlockChecker Message Service 依赖的黑名单检查接口。
type BlockChecker interface {
	CheckBlocked(ctx context.Context, fromID, toID int64) (bool, error)
}

// MQPublisher 消息队列发布接口。
type MQPublisher interface {
	Publish(ctx context.Context, exchange, routingKey string, body []byte) error
}

type MessageService struct {
	repo       *repo.MessageRepo
	cache      *repo.MessageCache
	blocker    BlockChecker
	mqPublisher MQPublisher
}

func NewMessageService(r *repo.MessageRepo, c *repo.MessageCache, blocker BlockChecker, mqPub MQPublisher) *MessageService {
	return &MessageService{repo: r, cache: c, blocker: blocker, mqPublisher: mqPub}
}

// SendMessage 存储一条新消息。单聊消息会先检查黑名单（被拉黑方拒绝接收）。
func (s *MessageService) SendMessage(ctx context.Context, fromID, toID int64, chatType, contentType int32, content string) (*model.Message, error) {
	// 单聊消息：检查是否被拉黑
	if chatType == model.ChatTypeSingle && s.blocker != nil {
		blocked, err := s.blocker.CheckBlocked(ctx, fromID, toID)
		if err != nil {
			return nil, err
		}
		if blocked {
			return nil, model.ErrBlockedByUser
		}
	}

	now := time.Now().UTC()
	msg := &model.Message{
		FromID:      fromID,
		ToID:        toID,
		ChatType:    chatType,
		ContentType: contentType,
		Content:     content,
		Status:      model.StatusSent,
		CreatedAt:   now,
	}
	id, err := s.repo.Insert(ctx, msg)
	if err != nil {
		return nil, err
	}
	msg.ID = id

	// 写入 Redis 热缓存（忽略缓存错误，不影响主流程）
	_ = s.cache.CacheMessage(ctx, msg)

	// 发布到 RabbitMQ，供 Push Service/Gateway 消费后 WebSocket 推送
	s.publishToMQ(ctx, msg)

	return msg, nil
}

// publishToMQ 将新消息异步发布到消息队列。失败仅记录日志，不阻塞主流程。
func (s *MessageService) publishToMQ(ctx context.Context, msg *model.Message) {
	if s.mqPublisher == nil {
		return
	}
	body, err := sonic.Marshal(msg)
	if err != nil {
		return
	}
	if err := s.mqPublisher.Publish(ctx, mq.ExchangeMessages, mq.RoutingKeyNewMsg, body); err != nil {
		// 发布失败不阻塞消息发送主流程
		_ = err
	}
}
// GetHistory 游标分页拉取消息历史。优先从 Redis 缓存读取，miss 时走 MySQL。
func (s *MessageService) GetHistory(ctx context.Context, userID, peerID int64, chatType int32, beforeTime int64, limit int32) ([]model.Message, bool, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if beforeTime == 0 {
		beforeTime = time.Now().UTC().UnixMilli() + 5000
	}

	// 优先从 Redis 缓存读取
	msgs, hasMore, err := s.cache.GetCachedHistory(ctx, chatType, userID, peerID, beforeTime, limit)
	if err == nil && len(msgs) > 0 {
		return msgs, hasMore, nil
	}

	// 缓存 miss，走 MySQL
	msgs, err = s.repo.FindHistory(ctx, userID, peerID, chatType, beforeTime, limit+1)
	if err != nil {
		return nil, false, err
	}

	hasMore = len(msgs) > int(limit)
	if hasMore {
		msgs = msgs[:limit]
	}
	return msgs, hasMore, nil
}

// MarkRead 将一批消息标记为已读。
func (s *MessageService) MarkRead(ctx context.Context, userID int64, msgIDs []int64) error {
	if len(msgIDs) == 0 {
		return nil
	}
	return s.repo.UpdateStatus(ctx, msgIDs, model.StatusRead)
}

// GetUnreadCount 获取某个会话中发送给当前用户的未读消息数量。
func (s *MessageService) GetUnreadCount(ctx context.Context, userID, peerID int64, chatType int32) (int32, error) {
	return s.repo.CountUnread(ctx, userID, peerID, chatType)
}

// UpdateDelivered 将消息状态更新为"已送达"（WebSocket 推送成功后调用）。
func (s *MessageService) UpdateDelivered(ctx context.Context, msgIDs []int64) error {
	if len(msgIDs) == 0 {
		return nil
	}
	return s.repo.UpdateStatus(ctx, msgIDs, model.StatusDelivered)
}
