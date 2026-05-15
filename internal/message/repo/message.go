package repo

import (
	"context"
	"database/sql"
	"github.com/jmoiron/sqlx"
	"github.com/novanexus/novanexus/internal/message/model"
)

type MessageRepo struct {
	db *sqlx.DB
}

func NewMessageRepo(db *sqlx.DB) *MessageRepo {
	return &MessageRepo{db: db}
}

// Insert stores a new message and returns its auto-increment ID.
func (r *MessageRepo) Insert(ctx context.Context, msg *model.Message) (int64, error) {
	query := `INSERT INTO messages (from_id, to_id, chat_type, content_type, content, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`
	result, err := r.db.ExecContext(ctx, query,
		msg.FromID, msg.ToID, msg.ChatType, msg.ContentType, msg.Content, msg.Status, msg.CreatedAt)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// FindHistory retrieves messages between two users (single chat) or within a group,
// paginated by a before_time cursor. Returns up to `limit` messages in descending time order.
func (r *MessageRepo) FindHistory(ctx context.Context, userID, peerID int64, chatType int32, beforeTime int64, limit int32) ([]model.Message, error) {
	var query string
	var args []interface{}

	if chatType == model.ChatTypeSingle {
		// Fetch messages where the user is either sender or receiver with the peer.
		query = `SELECT id, from_id, to_id, chat_type, content_type, content, status, created_at
			FROM messages
			WHERE chat_type = ?
			  AND ((from_id = ? AND to_id = ?) OR (from_id = ? AND to_id = ?))
			  AND created_at <= FROM_UNIXTIME(?)
			ORDER BY created_at DESC
			LIMIT ?`
		args = []interface{}{chatType, userID, peerID, peerID, userID, beforeTime / 1000, limit}
	} else {
		// Group chat: to_id is the group ID.
		query = `SELECT id, from_id, to_id, chat_type, content_type, content, status, created_at
			FROM messages
			WHERE to_id = ? AND chat_type = ?
			  AND created_at <= FROM_UNIXTIME(?)
			ORDER BY created_at DESC
			LIMIT ?`
		args = []interface{}{peerID, chatType, beforeTime / 1000, limit}
	}

	var msgs []model.Message
	err := r.db.SelectContext(ctx, &msgs, query, args...)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return msgs, err
}

// UpdateStatus sets the status for a list of message IDs.
func (r *MessageRepo) UpdateStatus(ctx context.Context, msgIDs []int64, status int32) error {
	if len(msgIDs) == 0 {
		return nil
	}
	query, args, err := sqlx.In(`UPDATE messages SET status = ? WHERE id IN (?)`, status, msgIDs)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, r.db.Rebind(query), args...)
	return err
}

// CountUnread returns the number of messages with status < read between a user and peer.
func (r *MessageRepo) CountUnread(ctx context.Context, userID, peerID int64, chatType int32) (int32, error) {
	var count int32
	var query string
	var args []interface{}

	if chatType == model.ChatTypeSingle {
		// Unread messages sent FROM the peer TO the user.
		query = `SELECT COUNT(*) FROM messages
			WHERE chat_type = ? AND from_id = ? AND to_id = ? AND status < ?`
		args = []interface{}{chatType, peerID, userID, model.StatusRead}
	} else {
		query = `SELECT COUNT(*) FROM messages
			WHERE chat_type = ? AND to_id = ? AND status < ? AND from_id != ?`
		args = []interface{}{chatType, peerID, model.StatusRead, userID}
	}

	err := r.db.GetContext(ctx, &count, query, args...)
	return count, err
}
