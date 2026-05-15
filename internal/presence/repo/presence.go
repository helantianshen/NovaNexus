package repo

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	onlineBitmapKey = "presence:online"   // Bitmap: SETBIT/GETBIT
	lastOnlineKey   = "presence:last_seen" // Hash: HSET/HGET
)

type PresenceRepo struct {
	rdb *redis.Client
}

func NewPresenceRepo(rdb *redis.Client) *PresenceRepo {
	return &PresenceRepo{rdb: rdb}
}

// SetOnline 标记用户上线。SETBIT online_users {userID} 1，同时更新最后在线时间。
func (r *PresenceRepo) SetOnline(ctx context.Context, userID int64) error {
	pipe := r.rdb.Pipeline()
	pipe.SetBit(ctx, onlineBitmapKey, userID, 1)
	pipe.HSet(ctx, lastOnlineKey, strconv.FormatInt(userID, 10), time.Now().UTC().Format(time.RFC3339))
	_, err := pipe.Exec(ctx)
	return err
}

// SetOffline 标记用户下线。SETBIT online_users {userID} 0。
func (r *PresenceRepo) SetOffline(ctx context.Context, userID int64) error {
	return r.rdb.SetBit(ctx, onlineBitmapKey, userID, 0).Err()
}

// IsOnline 查询单个用户是否在线。GETBIT。
func (r *PresenceRepo) IsOnline(ctx context.Context, userID int64) (bool, error) {
	val, err := r.rdb.GetBit(ctx, onlineBitmapKey, userID).Result()
	return val == 1, err
}

// BatchIsOnline 批量查询在线状态。对每个 ID 执行 GETBIT，用 Pipeline 批量发送。
func (r *PresenceRepo) BatchIsOnline(ctx context.Context, userIDs []int64) (map[int64]bool, error) {
	pipe := r.rdb.Pipeline()
	cmds := make([]*redis.IntCmd, len(userIDs))
	for i, id := range userIDs {
		cmds[i] = pipe.GetBit(ctx, onlineBitmapKey, id)
	}
	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return nil, err
	}
	result := make(map[int64]bool, len(userIDs))
	for i, cmd := range cmds {
		result[userIDs[i]] = cmd.Val() == 1
	}
	return result, nil
}

// GetLastOnline 查询用户最后在线时间。HGET last_online {userID}。
func (r *PresenceRepo) GetLastOnline(ctx context.Context, userID int64) (time.Time, error) {
	val, err := r.rdb.HGet(ctx, lastOnlineKey, strconv.FormatInt(userID, 10)).Result()
	if err != nil {
		if err == redis.Nil {
			return time.Time{}, nil
		}
		return time.Time{}, err
	}
	t, err := time.Parse(time.RFC3339, val)
	if err != nil {
		return time.Time{}, nil
	}
	return t, nil
}
