package model

import "time"

// 群类型
const (
	TypePublic  = 1
	TypePrivate = 2
)

// 成员角色
const (
	RoleOwner  = 1
	RoleAdmin  = 2
	RoleMember = 3
)

// Group 群组信息。
type Group struct {
	ID           int64     `db:"id"`
	Name         string    `db:"name"`
	Avatar       string    `db:"avatar"`
	OwnerID      int64     `db:"owner_id"`
	Announcement string    `db:"announcement"`
	Type         int32     `db:"type"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

// GroupMember 群成员。
type GroupMember struct {
	ID       int64     `db:"id"`
	GroupID  int64     `db:"group_id"`
	UserID   int64     `db:"user_id"`
	Role     int32     `db:"role"`
	JoinedAt time.Time `db:"joined_at"`
}

// GroupInfo 展示用的群信息（含群主昵称、成员数）。
type GroupInfo struct {
	GroupID       int64  `json:"group_id"`
	Name          string `json:"name"`
	Avatar        string `json:"avatar"`
	OwnerID       int64  `json:"owner_id"`
	OwnerNickname string `json:"owner_nickname"`
	Announcement  string `json:"announcement"`
	Type          int32  `json:"type"`
	MemberCount   int32  `json:"member_count"`
	CreatedAt     string `json:"created_at"`
}

// MemberInfo 展示用的成员信息（含昵称头像）。
type MemberInfo struct {
	UserID   int64  `json:"user_id"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Role     int32  `json:"role"`
	JoinedAt string `json:"joined_at"`
}

type BizError struct {
	Code int32
	Msg  string
}

func (e *BizError) Error() string { return e.Msg }

var (
	ErrGroupNotFound    = &BizError{Code: 10401, Msg: "群不存在或已解散"}
	ErrNotOwner         = &BizError{Code: 10402, Msg: "仅群主可执行此操作"}
	ErrNotOwnerOrAdmin  = &BizError{Code: 10403, Msg: "仅群主或管理员可执行此操作"}
	ErrAlreadyMember    = &BizError{Code: 10404, Msg: "已是群成员"}
	ErrNotMember        = &BizError{Code: 10405, Msg: "不是群成员"}
	ErrPrivateGroup     = &BizError{Code: 10406, Msg: "私有群需邀请才能加入"}
	ErrCannotKickOwner  = &BizError{Code: 10407, Msg: "不能踢出群主"}
	ErrCannotKickSelf   = &BizError{Code: 10408, Msg: "不能踢出自己"}
	ErrOwnerCannotLeave = &BizError{Code: 10409, Msg: "群主不能退出，请先转让群或解散群"}
)
