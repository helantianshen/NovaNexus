package service

import (
	"context"
	"time"

	"github.com/novanexus/novanexus/internal/friend/model"
	"github.com/novanexus/novanexus/internal/friend/repo"
)

// PresenceClient Friend Service 依赖的在线状态接口（避免直接导入 Kitex 生成代码）。
type PresenceClient interface {
	BatchGetStatus(ctx context.Context, userIDs []int64) (map[int64]bool, error)
}

// UserBrief 用户简要信息（昵称 + 头像）。
type UserBrief struct {
	Nickname string
	Avatar   string
}

// UserClient Friend Service 依赖的用户信息接口。
type UserClient interface {
	BatchGetUserInfo(ctx context.Context, userIDs []int64) (map[int64]UserBrief, error)
}

type FriendService struct {
	repo        *repo.FriendRepo
	userClient  UserClient
	presenceCli PresenceClient
}

func NewFriendService(r *repo.FriendRepo, userClient UserClient, presenceCli PresenceClient) *FriendService {
	return &FriendService{repo: r, userClient: userClient, presenceCli: presenceCli}
}

// SendRequest 发送好友申请。
func (s *FriendService) SendRequest(ctx context.Context, fromID, toID int64, message string) (int64, error) {
	if fromID == toID {
		return 0, model.ErrCannotAddSelf
	}
	// 检查是否已被对方拉黑
	blocked, err := s.repo.IsBlocked(ctx, fromID, toID)
	if err != nil {
		return 0, err
	}
	if blocked {
		return 0, model.ErrBlockedByUser
	}
	// 检查是否已经是好友
	friend, err := s.repo.IsFriend(ctx, fromID, toID)
	if err != nil {
		return 0, err
	}
	if friend {
		return 0, model.ErrAlreadyFriends
	}
	// 检查是否已有待处理申请
	existing, err := s.repo.FindPendingRequest(ctx, fromID, toID)
	if err != nil {
		return 0, err
	}
	if existing != nil {
		return 0, model.ErrRequestExists
	}

	return s.repo.InsertRequest(ctx, fromID, toID, message)
}

// HandleRequest 处理好友申请（同意/拒绝）。
func (s *FriendService) HandleRequest(ctx context.Context, userID, requestID int64, action int32) error {
	req, err := s.repo.FindRequestByID(ctx, requestID)
	if err != nil {
		return err
	}
	if req == nil || req.ToID != userID || req.Status != model.RequestPending {
		return model.ErrRequestNotFound
	}

	if action == model.RequestAccepted {
		if err := s.repo.InsertFriendship(ctx, req.FromID, req.ToID); err != nil {
			return err
		}
	}
	return s.repo.UpdateRequestStatus(ctx, requestID, action)
}

// DeleteFriend 删除好友。
func (s *FriendService) DeleteFriend(ctx context.Context, userID, friendID int64) error {
	friend, err := s.repo.IsFriend(ctx, userID, friendID)
	if err != nil {
		return err
	}
	if !friend {
		return model.ErrNotFriends
	}
	return s.repo.DeleteFriendship(ctx, userID, friendID)
}

// GetFriends 获取好友列表（组装用户昵称、头像、在线状态）。
func (s *FriendService) GetFriends(ctx context.Context, userID int64) ([]model.FriendInfo, error) {
	relations, err := s.repo.FindFriendsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	friendIDs := make([]int64, len(relations))
	for i, rel := range relations {
		friendIDs[i] = rel.FriendID
	}

	// 批量查询用户信息
	userMap := make(map[int64]UserBrief)
	if s.userClient != nil {
		userMap, _ = s.userClient.BatchGetUserInfo(ctx, friendIDs)
	}

	// 批量查询在线状态
	onlineMap := make(map[int64]bool)
	if s.presenceCli != nil {
		onlineMap, _ = s.presenceCli.BatchGetStatus(ctx, friendIDs)
	}

	result := make([]model.FriendInfo, 0, len(relations))
	for _, rel := range relations {
		info := model.FriendInfo{
			UserID:    rel.FriendID,
			Remark:    rel.Remark,
			IsOnline:  onlineMap[rel.FriendID],
			CreatedAt: rel.CreatedAt.Format(time.RFC3339),
		}
		if u, ok := userMap[rel.FriendID]; ok {
			info.Nickname = u.Nickname
			info.Avatar = u.Avatar
		}
		result = append(result, info)
	}
	return result, nil
}

// GetRequests 获取发给某用户的申请列表。
func (s *FriendService) GetRequests(ctx context.Context, userID int64) ([]model.RequestInfo, error) {
	reqs, err := s.repo.FindRequestsToUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 收集所有申请人 ID，批量查询用户信息
	fromIDs := make([]int64, len(reqs))
	for i, req := range reqs {
		fromIDs[i] = req.FromID
	}

	userMap := make(map[int64]UserBrief)
	if s.userClient != nil {
		userMap, _ = s.userClient.BatchGetUserInfo(ctx, fromIDs)
	}

	result := make([]model.RequestInfo, 0, len(reqs))
	for _, req := range reqs {
		info := model.RequestInfo{
			RequestID: req.ID,
			FromID:    req.FromID,
			ToID:      req.ToID,
			Message:   req.Message,
			Status:    req.Status,
			CreatedAt: req.CreatedAt.Format(time.RFC3339),
		}
		if u, ok := userMap[req.FromID]; ok {
			info.FromNickname = u.Nickname
			info.FromAvatar = u.Avatar
		}
		result = append(result, info)
	}
	return result, nil
}

// SetRemark 设置好友备注。
func (s *FriendService) SetRemark(ctx context.Context, userID, friendID int64, remark string) error {
	friend, err := s.repo.IsFriend(ctx, userID, friendID)
	if err != nil {
		return err
	}
	if !friend {
		return model.ErrNotFriends
	}
	return s.repo.UpdateRemark(ctx, userID, friendID, remark)
}

// BlockUser 拉黑用户，同时删除好友关系。
func (s *FriendService) BlockUser(ctx context.Context, userID, blockedID int64) error {
	blocked, err := s.repo.HasBlocked(ctx, userID, blockedID)
	if err != nil {
		return err
	}
	if blocked {
		return model.ErrAlreadyBlocked
	}
	// 如果是好友，先解除好友关系
	if friend, _ := s.repo.IsFriend(ctx, userID, blockedID); friend {
		_ = s.repo.DeleteFriendship(ctx, userID, blockedID)
	}
	return s.repo.InsertBlock(ctx, userID, blockedID)
}

// UnblockUser 取消拉黑。
func (s *FriendService) UnblockUser(ctx context.Context, userID, blockedID int64) error {
	blocked, err := s.repo.HasBlocked(ctx, userID, blockedID)
	if err != nil {
		return err
	}
	if !blocked {
		return model.ErrNotBlocked
	}
	return s.repo.DeleteBlock(ctx, userID, blockedID)
}

// GetBlockList 获取黑名单 ID 列表。
func (s *FriendService) GetBlockList(ctx context.Context, userID int64) ([]int64, error) {
	return s.repo.FindBlockedIDs(ctx, userID)
}

// CheckBlocked 检查 from 是否被 to 拉黑。
func (s *FriendService) CheckBlocked(ctx context.Context, fromID, toID int64) (bool, error) {
	return s.repo.IsBlocked(ctx, fromID, toID)
}
