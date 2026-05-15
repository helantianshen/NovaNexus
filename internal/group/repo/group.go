package repo

import (
	"context"
	"database/sql"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/novanexus/novanexus/internal/group/model"
)

type GroupRepo struct {
	db *sqlx.DB
}

func NewGroupRepo(db *sqlx.DB) *GroupRepo {
	return &GroupRepo{db: db}
}

// InsertGroup 创建群，同时将创建者添加为群主。
func (r *GroupRepo) InsertGroup(ctx context.Context, g *model.Group) (int64, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	now := time.Now().UTC()
	result, err := tx.ExecContext(ctx,
		`INSERT INTO groups_t (name, avatar, owner_id, type, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		g.Name, g.Avatar, g.OwnerID, g.Type, now, now)
	if err != nil {
		return 0, err
	}
	groupID, _ := result.LastInsertId()

	_, err = tx.ExecContext(ctx,
		`INSERT INTO group_members (group_id, user_id, role, joined_at) VALUES (?, ?, ?, ?)`,
		groupID, g.OwnerID, model.RoleOwner, now)
	if err != nil {
		return 0, err
	}

	return groupID, tx.Commit()
}

// FindGroupByID 按 ID 查群信息。
func (r *GroupRepo) FindGroupByID(ctx context.Context, groupID int64) (*model.Group, error) {
	var g model.Group
	err := r.db.GetContext(ctx, &g,
		`SELECT id, name, avatar, owner_id, announcement, type, created_at, updated_at FROM groups_t WHERE id = ?`, groupID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &g, err
}

// DeleteGroup 解散群（删除群和所有成员记录）。
func (r *GroupRepo) DeleteGroup(ctx context.Context, groupID int64) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `DELETE FROM group_members WHERE group_id = ?`, groupID)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `DELETE FROM groups_t WHERE id = ?`, groupID)
	if err != nil {
		return err
	}
	return tx.Commit()
}

// InsertMember 加入群。
func (r *GroupRepo) InsertMember(ctx context.Context, groupID, userID int64, role int32) error {
	query := `INSERT INTO group_members (group_id, user_id, role, joined_at) VALUES (?, ?, ?, ?)`
	_, err := r.db.ExecContext(ctx, query, groupID, userID, role, time.Now().UTC())
	return err
}

// DeleteMember 退出/踢出群。
func (r *GroupRepo) DeleteMember(ctx context.Context, groupID, userID int64) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM group_members WHERE group_id = ? AND user_id = ?`, groupID, userID)
	return err
}

// FindMember 查某用户在群内的成员记录。
func (r *GroupRepo) FindMember(ctx context.Context, groupID, userID int64) (*model.GroupMember, error) {
	var m model.GroupMember
	err := r.db.GetContext(ctx, &m,
		`SELECT id, group_id, user_id, role, joined_at FROM group_members WHERE group_id = ? AND user_id = ?`,
		groupID, userID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &m, err
}

// FindMembersByGroup 查群内所有成员。
func (r *GroupRepo) FindMembersByGroup(ctx context.Context, groupID int64) ([]model.GroupMember, error) {
	var members []model.GroupMember
	err := r.db.SelectContext(ctx, &members,
		`SELECT id, group_id, user_id, role, joined_at FROM group_members WHERE group_id = ? ORDER BY role ASC, joined_at ASC`,
		groupID)
	return members, err
}

// FindGroupsByUserID 查用户加入的所有群。
func (r *GroupRepo) FindGroupsByUserID(ctx context.Context, userID int64) ([]int64, error) {
	var ids []int64
	err := r.db.SelectContext(ctx, &ids,
		`SELECT group_id FROM group_members WHERE user_id = ? ORDER BY joined_at DESC`, userID)
	return ids, err
}

// CountMembers 查群成员数。
func (r *GroupRepo) CountMembers(ctx context.Context, groupID int64) (int32, error) {
	var count int32
	err := r.db.GetContext(ctx, &count,
		`SELECT COUNT(*) FROM group_members WHERE group_id = ?`, groupID)
	return count, err
}

// UpdateAnnouncement 更新群公告。
func (r *GroupRepo) UpdateAnnouncement(ctx context.Context, groupID int64, announcement string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE groups_t SET announcement = ?, updated_at = ? WHERE id = ?`,
		announcement, time.Now().UTC(), groupID)
	return err
}

// UpdateRole 更新成员角色。
func (r *GroupRepo) UpdateRole(ctx context.Context, groupID, userID int64, role int32) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE group_members SET role = ? WHERE group_id = ? AND user_id = ?`,
		role, groupID, userID)
	return err
}
