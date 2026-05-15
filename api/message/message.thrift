namespace go message

// ============================================================
// Message Service - Thrift IDL
// ============================================================

struct BaseResp {
    1: required i32 code,
    2: required string msg,
}

// 消息类型
// 1: text  2: image  3: file  4: voice
// 聊天类型
// 1: single (单聊)  2: group (群聊)
// 消息状态
// 1: sent  2: delivered  3: read

struct MessageInfo {
    1: required i64 msg_id,
    2: required i64 from_id,
    3: required i64 to_id,
    4: required i32 chat_type,
    5: required i32 content_type,
    6: required string content,
    7: required i32 status,
    8: required string created_at,
}

// ============================================================
// 发送消息
// ============================================================
struct SendMessageRequest {
    1: required i64 from_id,
    2: required i64 to_id,
    3: required i32 chat_type,      // 1=single 2=group
    4: required i32 content_type,    // 1=text 2=image 3=file 4=voice
    5: required string content,
}

struct SendMessageResponse {
    1: required BaseResp base,
    2: optional i64 msg_id,
    3: optional string created_at,
}

// ============================================================
// 拉取消息历史
// ============================================================
struct GetHistoryRequest {
    1: required i64 user_id,
    2: required i64 peer_id,         // 对方用户ID 或 群ID
    3: required i32 chat_type,
    4: optional i64 before_time,     // 毫秒时间戳，向前翻页游标
    5: required i32 limit,           // 每页条数
}

struct GetHistoryResponse {
    1: required BaseResp base,
    2: optional list<MessageInfo> messages,
    3: optional bool has_more,
}

// ============================================================
// 标记已读
// ============================================================
struct MarkReadRequest {
    1: required i64 user_id,
    2: required list<i64> msg_ids,
}

struct MarkReadResponse {
    1: required BaseResp base,
}

// ============================================================
// 获取未读数
// ============================================================
struct GetUnreadCountRequest {
    1: required i64 user_id,
    2: required i64 peer_id,
    3: required i32 chat_type,
}

struct GetUnreadCountResponse {
    1: required BaseResp base,
    2: optional i32 count,
}

// ============================================================
// Service
// ============================================================
service MessageService {
    SendMessageResponse SendMessage(1: SendMessageRequest req),
    GetHistoryResponse GetHistory(1: GetHistoryRequest req),
    MarkReadResponse MarkRead(1: MarkReadRequest req),
    GetUnreadCountResponse GetUnreadCount(1: GetUnreadCountRequest req),
}
