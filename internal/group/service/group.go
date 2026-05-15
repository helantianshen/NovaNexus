package service

import (
	"context"
	"time"

	"github.com/novanexus/novanexus/internal/group/model"
	"github.com/novanexus/novanexus/internal/group/repo"
)

// UserBrief 用户简要信息（昵称 + 头像）。
type UserBrief struct {
	Nickname string
	Avatar   string
}

// UserClient Group Service 依赖的用户信息接口。
type UserClient interface {
	BatchGetUserInfo(ctx context.Context, userIDs []int64) (map[int64]UserBrief, error)
}

type GroupService struct {
	repo       *repo.GroupRepo
	userClient UserClient
}

func NewGroupService(r *repo.GroupRepo, userClient UserClient) *GroupService {
	return &GroupService{repo: r, userClient: userClient}
}

// CreateGroup 创建群，创建者自动成为群主。
func (s *GroupService) CreateGroup(ctx context.Context, ownerID int64, name, avatar string, groupType int32) (int64, error) {
	if groupType == 0 {
		groupType = model.TypePrivate
	}
	g := &model.Group{
		Name:    name,
		Avatar:  avatar,
		OwnerID: ownerID,
		Type:    groupType,
	}
	return s.repo.InsertGroup(ctx, g)
}

// DissolveGroup 解散群（仅群主）。
func (s *GroupService) DissolveGroup(ctx context.Context, userID, groupID int64) error {
	g, err := s.repo.FindGroupByID(ctx, groupID)
	if err != nil {
		return err
	}
	if g == nil {
		return model.ErrGroupNotFound
	}
	if g.OwnerID != userID {
		return model.ErrNotOwner
	}
	return s.repo.DeleteGroup(ctx, groupID)
}

// JoinGroup 加入群。
func (s *GroupService) JoinGroup(ctx context.Context, userID, groupID int64) error {
	g, err := s.repo.FindGroupByID(ctx, groupID)
	if err != nil {
		return err
	}
	if g == nil {
		return model.ErrGroupNotFound
	}
	if g.Type == model.TypePrivate {
		return model.ErrPrivateGroup
	}
	m, _ := s.repo.FindMember(ctx, groupID, userID)
	if m != nil {
		return model.ErrAlreadyMember
	}
	return s.repo.InsertMember(ctx, groupID, userID, model.RoleMember)
}

// LeaveGroup 退出群。群主不能直接退出。
func (s *GroupService) LeaveGroup(ctx context.Context, userID, groupID int64) error {
	g, err := s.repo.FindGroupByID(ctx, groupID)
	if err != nil {
		return err
	}
	if g == nil {
		return model.ErrGroupNotFound
	}
	if g.OwnerID == userID {
		return model.ErrOwnerCannotLeave
	}
	m, _ := s.repo.FindMember(ctx, groupID, userID)
	if m == nil {
		return model.ErrNotMember
	}
	return s.repo.DeleteMember(ctx, groupID, userID)
}

// KickMember 踢出成员（群主/管理员可操作，不能踢群主或自己）。
func (s *GroupService) KickMember(ctx context.Context, operatorID, groupID, memberID int64) error {
	if operatorID == memberID {
		return model.ErrCannotKickSelf
	}
	op, err := s.repo.FindMember(ctx, groupID, operatorID)
	if err != nil || op == nil {
		return model.ErrNotMember
	}
	if op.Role != model.RoleOwner && op.Role != model.RoleAdmin {
		return model.ErrNotOwnerOrAdmin
	}
	target, err := s.repo.FindMember(ctx, groupID, memberID)
	if err != nil || target == nil {
		return model.ErrNotMember
	}
	if target.Role == model.RoleOwner {
		return model.ErrCannotKickOwner
	}
	return s.repo.DeleteMember(ctx, groupID, memberID)
}

// GetGroupInfo 获取群信息（含成员数、群主昵称）。
func (s *GroupService) GetGroupInfo(ctx context.Context, groupID int64) (*model.GroupInfo, error) {
	g, err := s.repo.FindGroupByID(ctx, groupID)
	if err != nil || g == nil {
		return nil, model.ErrGroupNotFound
	}
	count, _ := s.repo.CountMembers(ctx, groupID)
	info := &model.GroupInfo{
		GroupID:      g.ID,
		Name:         g.Name,
		Avatar:       g.Avatar,
		OwnerID:      g.OwnerID,
		Announcement: g.Announcement,
		Type:         g.Type,
		MemberCount:  count,
		CreatedAt:    g.CreatedAt.Format(time.RFC3339),
	}
	userMap := make(map[int64]UserBrief)
	if s.userClient != nil {
		userMap, _ = s.userClient.BatchGetUserInfo(ctx, []int64{g.OwnerID})
	}
	s.fillUserName(userMap, g.OwnerID, &info.OwnerNickname, nil)
	return info, nil
}

// GetMembers 获取群成员列表（含昵称头像）。
func (s *GroupService) GetMembers(ctx context.Context, groupID int64) ([]model.MemberInfo, error) {
	g, _ := s.repo.FindGroupByID(ctx, groupID)
	if g == nil {
		return nil, model.ErrGroupNotFound
	}
	members, err := s.repo.FindMembersByGroup(ctx, groupID)
	if err != nil {
		return nil, err
	}

	// 批量查询成员用户信息
	userIDs := make([]int64, len(members))
	for i, m := range members {
		userIDs[i] = m.UserID
	}
	userMap := make(map[int64]UserBrief)
	if s.userClient != nil {
		userMap, _ = s.userClient.BatchGetUserInfo(ctx, userIDs)
	}

	result := make([]model.MemberInfo, 0, len(members))
	for _, m := range members {
		info := model.MemberInfo{
			UserID:   m.UserID,
			Role:     m.Role,
			JoinedAt: m.JoinedAt.Format(time.RFC3339),
		}
		s.fillUserName(userMap, m.UserID, &info.Nickname, &info.Avatar)
		result = append(result, info)
	}
	return result, nil
}

// GetUserGroups 获取用户加入的群列表。
func (s *GroupService) GetUserGroups(ctx context.Context, userID int64) ([]model.GroupInfo, error) {
	ids, err := s.repo.FindGroupsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	result := make([]model.GroupInfo, 0, len(ids))
	for _, id := range ids {
		info, _ := s.GetGroupInfo(ctx, id)
		if info != nil {
			result = append(result, *info)
		}
	}
	return result, nil
}

// SetAnnouncement 设置群公告（群主/管理员）。
func (s *GroupService) SetAnnouncement(ctx context.Context, userID, groupID int64, announcement string) error {
	m, err := s.repo.FindMember(ctx, groupID, userID)
	if err != nil || m == nil {
		return model.ErrNotMember
	}
	if m.Role != model.RoleOwner && m.Role != model.RoleAdmin {
		return model.ErrNotOwnerOrAdmin
	}
	return s.repo.UpdateAnnouncement(ctx, groupID, announcement)
}

// SetRole 设置成员角色（仅群主可操作）。
func (s *GroupService) SetRole(ctx context.Context, operatorID, groupID, memberID int64, role int32) error {
	op, err := s.repo.FindMember(ctx, groupID, operatorID)
	if err != nil || op == nil {
		return model.ErrNotMember
	}
	if op.Role != model.RoleOwner {
		return model.ErrNotOwner
	}
	_, err = s.repo.FindMember(ctx, groupID, memberID)
	if err != nil {
		return model.ErrNotMember
	}
	return s.repo.UpdateRole(ctx, groupID, memberID, role)
}

func (s *GroupService) fillUserName(userMap map[int64]UserBrief, userID int64, nickname, avatar *string) {
	if u, ok := userMap[userID]; ok {
		if nickname != nil {
			*nickname = u.Nickname
		}
		if avatar != nil {
			*avatar = u.Avatar
		}
	}
}
