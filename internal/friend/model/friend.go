package model

import "time"

// 申请状态常量
const (
	RequestPending  = 1
	RequestAccepted = 2
	RequestRejected = 3
)

// FriendRequest 好友申请记录。
type FriendRequest struct {
	ID        int64     `db:"id"`
	FromID    int64     `db:"from_id"`
	ToID      int64     `db:"to_id"`
	Message   string    `db:"message"`
	Status    int32     `db:"status"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

// Friendship 好友关系（双向存储：A加B后插入(A,B)和(B,A)各一条）。
type Friendship struct {
	ID        int64     `db:"id"`
	UserID    int64     `db:"user_id"`
	FriendID  int64     `db:"friend_id"`
	Remark    string    `db:"remark"`
	CreatedAt time.Time `db:"created_at"`
}

// Block 黑名单。
type Block struct {
	ID        int64     `db:"id"`
	UserID    int64     `db:"user_id"`
	BlockedID int64     `db:"blocked_id"`
	CreatedAt time.Time `db:"created_at"`
}

// FriendInfo 好友列表返回项（含申请人昵称等信息，由 service 层组装）。
type FriendInfo struct {
	UserID    int64  `json:"user_id"`
	Nickname  string `json:"nickname"`
	Avatar    string `json:"avatar"`
	Remark    string `json:"remark"`
	IsOnline  bool   `json:"is_online"`
	CreatedAt string `json:"created_at"`
}

// RequestInfo 申请列表返回项（组装了申请人昵称头像）。
type RequestInfo struct {
	RequestID    int64  `json:"request_id"`
	FromID       int64  `json:"from_id"`
	FromNickname string `json:"from_nickname"`
	FromAvatar   string `json:"from_avatar"`
	ToID         int64  `json:"to_id"`
	Message      string `json:"message"`
	Status       int32  `json:"status"`
	CreatedAt    string `json:"created_at"`
}

// 领域错误
type BizError struct {
	Code int32
	Msg  string
}

func (e *BizError) Error() string { return e.Msg }

var (
	ErrAlreadyFriends   = &BizError{Code: 10301, Msg: "已经是好友"}
	ErrRequestExists    = &BizError{Code: 10302, Msg: "已发送过申请，请等待对方处理"}
	ErrRequestNotFound  = &BizError{Code: 10303, Msg: "申请不存在或已处理"}
	ErrNotFriends       = &BizError{Code: 10304, Msg: "不是好友关系"}
	ErrAlreadyBlocked   = &BizError{Code: 10305, Msg: "已拉黑该用户"}
	ErrNotBlocked       = &BizError{Code: 10306, Msg: "未拉黑该用户"}
	ErrCannotAddSelf    = &BizError{Code: 10307, Msg: "不能添加自己为好友"}
	ErrBlockedByUser    = &BizError{Code: 10308, Msg: "已被对方拉黑，无法发送申请"}
)
