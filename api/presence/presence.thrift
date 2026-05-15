namespace go presence

// ============================================================
// Presence Service - Thrift IDL
// ============================================================

struct BaseResp {
    1: required i32 code,
    2: required string msg,
}

// ============================================================
// 上线
// ============================================================
struct OnlineReq {
    1: required i64 user_id,
}

struct OnlineResp {
    1: required BaseResp base,
}

// ============================================================
// 下线
// ============================================================
struct OfflineReq {
    1: required i64 user_id,
}

struct OfflineResp {
    1: required BaseResp base,
}

// ============================================================
// 查询单个用户在线状态
// ============================================================
struct GetStatusReq {
    1: required i64 user_id,
}

struct GetStatusResp {
    1: required BaseResp base,
    2: required bool is_online,
    3: optional string last_online,  // RFC3339 格式
}

// ============================================================
// 批量查询在线状态（好友列表用）
// ============================================================
struct BatchGetStatusReq {
    1: required list<i64> user_ids,
}

struct BatchGetStatusResp {
    1: required BaseResp base,
    2: optional map<i64, bool> statuses,  // user_id → is_online
}

// ============================================================
// Service
// ============================================================
service PresenceService {
    OnlineResp Online(1: OnlineReq req),
    OfflineResp Offline(1: OfflineReq req),
    GetStatusResp GetStatus(1: GetStatusReq req),
    BatchGetStatusResp BatchGetStatus(1: BatchGetStatusReq req),
}
