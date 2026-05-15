package model

import "time"

// UserStatus 单个用户的在线状态信息。
type UserStatus struct {
	UserID     int64     `json:"user_id"`
	IsOnline   bool      `json:"is_online"`
	LastOnline time.Time `json:"last_online"`
}

// BizError 在线状态服务领域错误。
type BizError struct {
	Code int32
	Msg  string
}

func (e *BizError) Error() string { return e.Msg }
