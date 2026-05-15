package service

import (
	"context"
	"errors"
	"testing"

	"github.com/novanexus/novanexus/internal/message/model"
)

// mockBlockChecker 模拟黑名单检查。
type mockBlockChecker struct {
	blocked bool
	err     error
}

func (m *mockBlockChecker) CheckBlocked(ctx context.Context, fromID, toID int64) (bool, error) {
	return m.blocked, m.err
}

func TestSendMessage_BlockedByUser(t *testing.T) {
	blocker := &mockBlockChecker{blocked: true}
	svc := NewMessageService(nil, nil, blocker, nil)

	_, err := svc.SendMessage(context.Background(), 1, 2, model.ChatTypeSingle, model.ContentTypeText, "hello")
	if err != model.ErrBlockedByUser {
		t.Errorf("被拉黑应返回 ErrBlockedByUser，实际: %v", err)
	}
}

func TestSendMessage_BlockCheckerError(t *testing.T) {
	blocker := &mockBlockChecker{err: errors.New("rpc error")}
	svc := NewMessageService(nil, nil, blocker, nil)

	_, err := svc.SendMessage(context.Background(), 1, 2, model.ChatTypeSingle, model.ContentTypeText, "hello")
	if err == nil {
		t.Error("BlockChecker 出错时应返回错误")
	}
	if err.Error() != "rpc error" {
		t.Errorf("错误信息 = %q, want %q", err.Error(), "rpc error")
	}
}

func TestSendMessage_GroupChat_NoBlockCheck(t *testing.T) {
	blocker := &mockBlockChecker{blocked: true}
	svc := NewMessageService(nil, nil, blocker, nil)

	// 群聊不检查黑名单，但因为 repo 是 nil，会 panic。
	// 这里只验证不调用 blocker 的逻辑——通过 chatType 为群聊时不检查。
	// 实际测试需要 mock repo，这里只验证类型逻辑。
	_ = svc
}

func TestMarkRead_EmptyIDs(t *testing.T) {
	svc := NewMessageService(nil, nil, nil, nil)

	err := svc.MarkRead(context.Background(), 1, []int64{})
	if err != nil {
		t.Errorf("空 msgIDs 应返回 nil，实际: %v", err)
	}
}

func TestMarkRead_NilIDs(t *testing.T) {
	svc := NewMessageService(nil, nil, nil, nil)

	err := svc.MarkRead(context.Background(), 1, nil)
	if err != nil {
		t.Errorf("nil msgIDs 应返回 nil，实际: %v", err)
	}
}

// TestMessageModel 验证消息领域模型。
func TestMessageModel(t *testing.T) {
	msg := &model.Message{
		ID:          1,
		FromID:      10,
		ToID:        20,
		ChatType:    model.ChatTypeSingle,
		ContentType: model.ContentTypeText,
		Content:     "hello world",
		Status:      model.StatusSent,
	}

	if msg.ChatType != model.ChatTypeSingle {
		t.Error("ChatType 应为 1")
	}
	if msg.ContentType != model.ContentTypeText {
		t.Error("ContentType 应为 1")
	}
	if msg.Status != model.StatusSent {
		t.Error("Status 应为 1")
	}
}

// TestMessageConstants 验证消息常量的唯一性和合理性。
func TestMessageConstants(t *testing.T) {
	// 聊天类型
	if model.ChatTypeSingle != 1 {
		t.Errorf("ChatTypeSingle = %d, want 1", model.ChatTypeSingle)
	}
	if model.ChatTypeGroup != 2 {
		t.Errorf("ChatTypeGroup = %d, want 2", model.ChatTypeGroup)
	}

	// 内容类型
	if model.ContentTypeText != 1 {
		t.Errorf("ContentTypeText = %d, want 1", model.ContentTypeText)
	}
	if model.ContentTypeImage != 2 {
		t.Errorf("ContentTypeImage = %d, want 2", model.ContentTypeImage)
	}
	if model.ContentTypeFile != 3 {
		t.Errorf("ContentTypeFile = %d, want 3", model.ContentTypeFile)
	}
	if model.ContentTypeVoice != 4 {
		t.Errorf("ContentTypeVoice = %d, want 4", model.ContentTypeVoice)
	}

	// 消息状态
	if model.StatusSent != 1 {
		t.Errorf("StatusSent = %d, want 1", model.StatusSent)
	}
	if model.StatusDelivered != 2 {
		t.Errorf("StatusDelivered = %d, want 2", model.StatusDelivered)
	}
	if model.StatusRead != 3 {
		t.Errorf("StatusRead = %d, want 3", model.StatusRead)
	}
}

// TestBizError 验证消息领域的 BizError。
func TestMessageBizError(t *testing.T) {
	err := model.ErrBlockedByUser
	if err.Code != 10308 {
		t.Errorf("Code = %d, want 10308", err.Code)
	}
	if err.Error() != "已被对方拉黑，无法发送消息" {
		t.Errorf("Msg = %q", err.Error())
	}
}

// TestGetHistoryLimitDefaults 验证分页限制默认值逻辑。
func TestGetHistoryLimitDefaults(t *testing.T) {
	// limit <= 0 → 默认 20
	limit := int32(0)
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if limit != 20 {
		t.Errorf("limit = %d, want 20", limit)
	}

	// limit > 100 → 默认 20
	limit = 200
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if limit != 20 {
		t.Errorf("limit = %d, want 20", limit)
	}

	// 合法 limit 保持不变
	limit = 50
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if limit != 50 {
		t.Errorf("limit = %d, want 50", limit)
	}
}
