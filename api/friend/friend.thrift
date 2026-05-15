namespace go friend

// ============================================================
// Friend Service - Thrift IDL
// ============================================================

struct BaseResp {
    1: required i32 code,
    2: required string msg,
}

// 好友申请状态: 1=pending 2=accepted 3=rejected
struct FriendRequestInfo {
    1: required i64 request_id,
    2: required i64 from_id,
    3: required string from_nickname,
    4: required string from_avatar,
    5: required i64 to_id,
    6: optional string message,
    7: required i32 status,
    8: required string created_at,
}

// 好友信息（含备注和在线状态）
struct FriendInfo {
    1: required i64 user_id,
    2: required string nickname,
    3: required string avatar,
    4: optional string remark,
    5: required bool is_online,
    6: required string created_at,
}

// ============================================================
// 发送好友申请
// ============================================================
struct SendRequestReq {
    1: required i64 from_id,
    2: required i64 to_id,
    3: optional string message,
}

struct SendRequestResp {
    1: required BaseResp base,
    2: optional i64 request_id,
}

// ============================================================
// 处理好友申请（同意/拒绝）
// ============================================================
struct HandleRequestReq {
    1: required i64 user_id,       // 当前用户（被申请方）
    2: required i64 request_id,
    3: required i32 action,         // 2=同意 3=拒绝
}

struct HandleRequestResp {
    1: required BaseResp base,
}

// ============================================================
// 删除好友
// ============================================================
struct DeleteFriendReq {
    1: required i64 user_id,
    2: required i64 friend_id,
}

struct DeleteFriendResp {
    1: required BaseResp base,
}

// ============================================================
// 获取好友列表
// ============================================================
struct GetFriendsReq {
    1: required i64 user_id,
}

struct GetFriendsResp {
    1: required BaseResp base,
    2: optional list<FriendInfo> friends,
}

// ============================================================
// 获取收到的申请列表
// ============================================================
struct GetRequestsReq {
    1: required i64 user_id,
}

struct GetRequestsResp {
    1: required BaseResp base,
    2: optional list<FriendRequestInfo> requests,
}

// ============================================================
// 设置好友备注
// ============================================================
struct SetRemarkReq {
    1: required i64 user_id,
    2: required i64 friend_id,
    3: required string remark,
}

struct SetRemarkResp {
    1: required BaseResp base,
}

// ============================================================
// 拉黑/取消拉黑
// ============================================================
struct BlockUserReq {
    1: required i64 user_id,
    2: required i64 blocked_id,
}

struct BlockUserResp {
    1: required BaseResp base,
}

struct UnblockUserReq {
    1: required i64 user_id,
    2: required i64 blocked_id,
}

struct UnblockUserResp {
    1: required BaseResp base,
}

struct GetBlockListReq {
    1: required i64 user_id,
}

struct GetBlockListResp {
    1: required BaseResp base,
    2: optional list<i64> blocked_ids,
}

// ============================================================
// 检查是否被拉黑（Message Service 发消息前调用）
// ============================================================
struct CheckBlockedReq {
    1: required i64 from_id,
    2: required i64 to_id,
}

struct CheckBlockedResp {
    1: required BaseResp base,
    2: required bool is_blocked,
}

// ============================================================
// Service
// ============================================================
service FriendService {
    SendRequestResp SendRequest(1: SendRequestReq req),
    HandleRequestResp HandleRequest(1: HandleRequestReq req),
    DeleteFriendResp DeleteFriend(1: DeleteFriendReq req),
    GetFriendsResp GetFriends(1: GetFriendsReq req),
    GetRequestsResp GetRequests(1: GetRequestsReq req),
    SetRemarkResp SetRemark(1: SetRemarkReq req),
    BlockUserResp BlockUser(1: BlockUserReq req),
    UnblockUserResp UnblockUser(1: UnblockUserReq req),
    GetBlockListResp GetBlockList(1: GetBlockListReq req),
    CheckBlockedResp CheckBlocked(1: CheckBlockedReq req),
}
