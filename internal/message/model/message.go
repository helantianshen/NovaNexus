package model

import "time"

// Message represents a chat message in the database.
type Message struct {
	ID          int64     `db:"id" json:"msg_id"`
	FromID      int64     `db:"from_id" json:"from_id"`
	ToID        int64     `db:"to_id" json:"to_id"`
	ChatType    int32     `db:"chat_type" json:"chat_type"`
	ContentType int32     `db:"content_type" json:"content_type"`
	Content     string    `db:"content" json:"content"`
	Status      int32     `db:"status" json:"status"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

// Chat type constants.
const (
	ChatTypeSingle = 1
	ChatTypeGroup  = 2
)

// Content type constants.
const (
	ContentTypeText  = 1
	ContentTypeImage = 2
	ContentTypeFile  = 3
	ContentTypeVoice = 4
)

// Message status constants.
const (
	StatusSent      = 1
	StatusDelivered = 2
	StatusRead      = 3
)

// BizError 消息领域的业务错误。
type BizError struct {
	Code int32
	Msg  string
}

func (e *BizError) Error() string { return e.Msg }

var (
	ErrBlockedByUser = &BizError{Code: 10308, Msg: "已被对方拉黑，无法发送消息"}
)
