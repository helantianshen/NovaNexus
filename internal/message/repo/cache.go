package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/bytedance/sonic"
	"github.com/novanexus/novanexus/internal/message/model"
	"github.com/redis/go-redis/v9"
)

// MessageCache 消息的 Redis 缓存层。
// 用 ZSET 存储每个会话的热消息，score 为消息创建时间的 Unix 秒数。
type MessageCache struct {
	rdb *redis.Client
}

func NewMessageCache(rdb *redis.Client) *MessageCache {
	return &MessageCache{rdb: rdb}
}

// 单聊会话的缓存 key：用两个用户 ID 的固定排序保证 A→B 和 B→A 共用一个缓存。
func chatKey(chatType int32, userA, userB int64) string {
	if chatType == model.ChatTypeSingle {
		if userA > userB {
			userA, userB = userB, userA
		}
	}
	return fmt.Sprintf("chat:%d:%d:%d", chatType, userA, userB)
}

const maxCachedMessages = 100 // 每个会话最多缓存最近 100 条消息

// CacheMessage 将一条新消息写入 Redis ZSET 缓存。
func (c *MessageCache) CacheMessage(ctx context.Context, msg *model.Message) error {
	key := chatKey(msg.ChatType, msg.FromID, msg.ToID)
	data, _ := sonic.Marshal(msg)

	err := c.rdb.ZAdd(ctx, key, redis.Z{
		Score:  float64(msg.CreatedAt.Unix()),
		Member: string(data),
	}).Err()
	if err != nil {
		return err
	}

	// 只保留最近 N 条，删除超出部分
	return c.rdb.ZRemRangeByRank(ctx, key, 0, -(maxCachedMessages + 1)).Err()
}

// GetCachedHistory 从 Redis 缓存中获取会话的消息历史。
// beforeTime 为毫秒时间戳分页游标，limit 为期望条数。
// 返回消息列表和是否还有更多数据。
func (c *MessageCache) GetCachedHistory(ctx context.Context, chatType int32, userA, userB int64, beforeTime int64, limit int32) ([]model.Message, bool, error) {
	key := chatKey(chatType, userA, userB)
	before := float64(beforeTime / 1000)
	if beforeTime == 0 {
		before = float64(time.Now().Unix() + 3600) // 未来时间，取全部
	}

	results, err := c.rdb.ZRevRangeByScore(ctx, key, &redis.ZRangeBy{
		Min:    "0",
		Max:    fmt.Sprintf("%d", int64(before)),
		Offset: 0,
		Count:  int64(limit + 1), // 多取一条判断 hasMore
	}).Result()
	if err != nil {
		return nil, false, err
	}

	hasMore := len(results) > int(limit)
	if hasMore {
		results = results[:limit]
	}

	msgs := make([]model.Message, 0, len(results))
	for _, r := range results {
		var m model.Message
		if sonic.Unmarshal([]byte(r), &m) == nil {
			msgs = append(msgs, m)
		}
	}

	return msgs, hasMore, nil
}
