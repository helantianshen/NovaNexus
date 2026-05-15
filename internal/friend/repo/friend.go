package repo

import (
	"context"
	"database/sql"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/novanexus/novanexus/internal/friend/model"
)

type FriendRepo struct {
	db *sqlx.DB
}

func NewFriendRepo(db *sqlx.DB) *FriendRepo {
	return &FriendRepo{db: db}
}

// ============================================================
// 好友申请
// ============================================================

// InsertRequest 创建好友申请。
func (r *FriendRepo) InsertRequest(ctx context.Context, fromID, toID int64, message string) (int64, error) {
	query := `INSERT INTO friend_requests (from_id, to_id, message, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`
	result, err := r.db.ExecContext(ctx, query, fromID, toID, message, model.RequestPending, time.Now(), time.Now())
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// FindRequestByID 按 ID 查询申请。
func (r *FriendRepo) FindRequestByID(ctx context.Context, requestID int64) (*model.FriendRequest, error) {
	var req model.FriendRequest
	query := `SELECT id, from_id, to_id, message, status, created_at, updated_at
		FROM friend_requests WHERE id = ?`
	err := r.db.GetContext(ctx, &req, query, requestID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &req, err
}

// FindPendingRequest 查询两个用户之间是否已有待处理的申请。
func (r *FriendRepo) FindPendingRequest(ctx context.Context, fromID, toID int64) (*model.FriendRequest, error) {
	var req model.FriendRequest
	query := `SELECT id, from_id, to_id, message, status, created_at, updated_at
		FROM friend_requests WHERE from_id = ? AND to_id = ? AND status = ?`
	err := r.db.GetContext(ctx, &req, query, fromID, toID, model.RequestPending)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &req, err
}

// UpdateRequestStatus 更新申请状态。
func (r *FriendRepo) UpdateRequestStatus(ctx context.Context, requestID int64, status int32) error {
	query := `UPDATE friend_requests SET status = ?, updated_at = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, status, time.Now(), requestID)
	return err
}

// FindRequestsToUser 查询发给某用户的所有申请（待处理和已处理的都返回）。
func (r *FriendRepo) FindRequestsToUser(ctx context.Context, userID int64) ([]model.FriendRequest, error) {
	var reqs []model.FriendRequest
	query := `SELECT id, from_id, to_id, message, status, created_at, updated_at
		FROM friend_requests WHERE to_id = ? ORDER BY created_at DESC`
	err := r.db.SelectContext(ctx, &reqs, query, userID)
	return reqs, err
}

// ============================================================
// 好友关系
// ============================================================

// InsertFriendship 双向插入好友关系。
func (r *FriendRepo) InsertFriendship(ctx context.Context, userA, userB int64) error {
	now := time.Now().UTC()
	query := `INSERT INTO friendships (user_id, friend_id, created_at) VALUES (?, ?, ?), (?, ?, ?)`
	_, err := r.db.ExecContext(ctx, query, userA, userB, now, userB, userA, now)
	return err
}

// DeleteFriendship 双向删除好友关系。
func (r *FriendRepo) DeleteFriendship(ctx context.Context, userA, userB int64) error {
	query := `DELETE FROM friendships WHERE (user_id = ? AND friend_id = ?) OR (user_id = ? AND friend_id = ?)`
	_, err := r.db.ExecContext(ctx, query, userA, userB, userB, userA)
	return err
}

// FindFriendsByUserID 查询某用户的所有好友 ID 及备注。
func (r *FriendRepo) FindFriendsByUserID(ctx context.Context, userID int64) ([]model.Friendship, error) {
	var friends []model.Friendship
	query := `SELECT id, user_id, friend_id, remark, created_at
		FROM friendships WHERE user_id = ? ORDER BY created_at DESC`
	err := r.db.SelectContext(ctx, &friends, query, userID)
	return friends, err
}

// IsFriend 检查两个用户是否为好友。
func (r *FriendRepo) IsFriend(ctx context.Context, userA, userB int64) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM friendships WHERE user_id = ? AND friend_id = ?`
	err := r.db.GetContext(ctx, &count, query, userA, userB)
	return count > 0, err
}

// UpdateRemark 更新好友备注。
func (r *FriendRepo) UpdateRemark(ctx context.Context, userID, friendID int64, remark string) error {
	query := `UPDATE friendships SET remark = ? WHERE user_id = ? AND friend_id = ?`
	_, err := r.db.ExecContext(ctx, query, remark, userID, friendID)
	return err
}

// ============================================================
// 黑名单
// ============================================================

// InsertBlock 拉黑用户。
func (r *FriendRepo) InsertBlock(ctx context.Context, userID, blockedID int64) error {
	query := `INSERT INTO blocks (user_id, blocked_id, created_at) VALUES (?, ?, ?)`
	_, err := r.db.ExecContext(ctx, query, userID, blockedID, time.Now().UTC())
	return err
}

// DeleteBlock 取消拉黑。
func (r *FriendRepo) DeleteBlock(ctx context.Context, userID, blockedID int64) error {
	query := `DELETE FROM blocks WHERE user_id = ? AND blocked_id = ?`
	_, err := r.db.ExecContext(ctx, query, userID, blockedID)
	return err
}

// IsBlocked 检查 userA 是否被 userB 拉黑（B拉黑了A，A不能给B发消息）。
// 用于消息发送前的检查。
func (r *FriendRepo) IsBlocked(ctx context.Context, userA, userB int64) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM blocks WHERE user_id = ? AND blocked_id = ?`
	err := r.db.GetContext(ctx, &count, query, userB, userA)
	return count > 0, err
}

// HasBlocked 检查 userID 是否拉黑了 blockedID（用于取消拉黑/重复拉黑检查）。
func (r *FriendRepo) HasBlocked(ctx context.Context, userID, blockedID int64) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM blocks WHERE user_id = ? AND blocked_id = ?`
	err := r.db.GetContext(ctx, &count, query, userID, blockedID)
	return count > 0, err
}

// FindBlockedIDs 查询某用户拉黑的所有用户 ID。
func (r *FriendRepo) FindBlockedIDs(ctx context.Context, userID int64) ([]int64, error) {
	var ids []int64
	query := `SELECT blocked_id FROM blocks WHERE user_id = ?`
	err := r.db.SelectContext(ctx, &ids, query, userID)
	return ids, err
}
