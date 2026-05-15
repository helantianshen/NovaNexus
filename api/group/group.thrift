namespace go group

// ============================================================
// Group Service - Thrift IDL
// ============================================================

struct BaseResp {
    1: required i32 code,
    2: required string msg,
}

// 群角色: 1=owner 2=admin 3=member
// 群类型: 1=public(自由加入) 2=private(需邀请)

struct GroupInfo {
    1: required i64 group_id,
    2: required string name,
    3: required string avatar,
    4: required i64 owner_id,
    5: required string owner_nickname,
    6: required string announcement,
    7: required i32 type,            // 1=public 2=private
    8: required i32 member_count,
    9: required string created_at,
}

struct MemberInfo {
    1: required i64 user_id,
    2: required string nickname,
    3: required string avatar,
    4: required i32 role,            // 1=owner 2=admin 3=member
    5: required string joined_at,
}

// ============================================================
// 创建群
// ============================================================
struct CreateGroupReq {
    1: required i64 owner_id,
    2: required string name,
    3: optional string avatar,
    4: optional i32 type,            // 默认 2=private
}

struct CreateGroupResp {
    1: required BaseResp base,
    2: optional i64 group_id,
}

// ============================================================
// 解散群（仅群主）
// ============================================================
struct DissolveGroupReq {
    1: required i64 user_id,
    2: required i64 group_id,
}

struct DissolveGroupResp {
    1: required BaseResp base,
}

// ============================================================
// 加入群
// ============================================================
struct JoinGroupReq {
    1: required i64 user_id,
    2: required i64 group_id,
}

struct JoinGroupResp {
    1: required BaseResp base,
}

// ============================================================
// 退出群
// ============================================================
struct LeaveGroupReq {
    1: required i64 user_id,
    2: required i64 group_id,
}

struct LeaveGroupResp {
    1: required BaseResp base,
}

// ============================================================
// 踢出成员（群主/管理员）
// ============================================================
struct KickMemberReq {
    1: required i64 operator_id,
    2: required i64 group_id,
    3: required i64 member_id,
}

struct KickMemberResp {
    1: required BaseResp base,
}

// ============================================================
// 获取群信息
// ============================================================
struct GetGroupInfoReq {
    1: required i64 group_id,
}

struct GetGroupInfoResp {
    1: required BaseResp base,
    2: optional GroupInfo info,
}

// ============================================================
// 获取群成员列表
// ============================================================
struct GetMembersReq {
    1: required i64 group_id,
}

struct GetMembersResp {
    1: required BaseResp base,
    2: optional list<MemberInfo> members,
}

// ============================================================
// 获取用户加入的群列表
// ============================================================
struct GetUserGroupsReq {
    1: required i64 user_id,
}

struct GetUserGroupsResp {
    1: required BaseResp base,
    2: optional list<GroupInfo> groups,
}

// ============================================================
// 设置群公告（群主/管理员）
// ============================================================
struct SetAnnouncementReq {
    1: required i64 user_id,
    2: required i64 group_id,
    3: required string announcement,
}

struct SetAnnouncementResp {
    1: required BaseResp base,
}

// ============================================================
// 设置成员角色（群主可设置管理员，群主可转让）
// ============================================================
struct SetRoleReq {
    1: required i64 operator_id,
    2: required i64 group_id,
    3: required i64 member_id,
    4: required i32 role,            // 2=admin 3=member（1=owner 需用转让接口）
}

struct SetRoleResp {
    1: required BaseResp base,
}

// ============================================================
// Service
// ============================================================
service GroupService {
    CreateGroupResp CreateGroup(1: CreateGroupReq req),
    DissolveGroupResp DissolveGroup(1: DissolveGroupReq req),
    JoinGroupResp JoinGroup(1: JoinGroupReq req),
    LeaveGroupResp LeaveGroup(1: LeaveGroupReq req),
    KickMemberResp KickMember(1: KickMemberReq req),
    GetGroupInfoResp GetGroupInfo(1: GetGroupInfoReq req),
    GetMembersResp GetMembers(1: GetMembersReq req),
    GetUserGroupsResp GetUserGroups(1: GetUserGroupsReq req),
    SetAnnouncementResp SetAnnouncement(1: SetAnnouncementReq req),
    SetRoleResp SetRole(1: SetRoleReq req),
}
