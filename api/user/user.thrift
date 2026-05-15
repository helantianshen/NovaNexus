namespace go user

// ============================================================
// User Service - Thrift IDL
// ============================================================

// 通用响应状态
struct BaseResp {
    1: required i32 code,           // 业务状态码
    2: required string msg,         // 状态信息
}

// 用户信息
struct UserInfo {
    1: required i64 user_id,
    2: required string username,
    3: required string nickname,
    4: required string avatar,
    5: required string email,
    6: required string phone,
    7: required i32 gender,         // 0:unknown 1:male 2:female
    8: required string created_at,
    9: required string updated_at,
}

// ============================================================
// 注册
// ============================================================
struct RegisterRequest {
    1: required string username,
    2: required string password,
    3: required string nickname,
    4: optional string email,
    5: optional string phone,
}

struct RegisterResponse {
    1: required BaseResp base,
    2: optional i64 user_id,
}

// ============================================================
// 登录
// ============================================================
struct LoginRequest {
    1: required string username,
    2: required string password,
}

struct LoginResponse {
    1: required BaseResp base,
    2: optional string token,          // JWT access token
    3: optional string refresh_token,
    4: optional UserInfo user,
}

// ============================================================
// 获取用户资料
// ============================================================
struct GetUserRequest {
    1: required i64 user_id,
}

struct GetUserResponse {
    1: required BaseResp base,
    2: optional UserInfo user,
}

// ============================================================
// 更新用户资料
// ============================================================
struct UpdateUserRequest {
    1: required i64 user_id,
    2: optional string nickname,
    3: optional string avatar,
    4: optional string email,
    5: optional string phone,
    6: optional i32 gender,
}

struct UpdateUserResponse {
    1: required BaseResp base,
    2: optional UserInfo user,
}

// ============================================================
// 刷新 Token
// ============================================================
struct RefreshTokenRequest {
    1: required string refresh_token,
}

struct RefreshTokenResponse {
    1: required BaseResp base,
    2: optional string token,
    3: optional string refresh_token,
}

// ============================================================
// 批量获取用户信息
// ============================================================
struct BatchGetUserInfoRequest {
    1: required list<i64> user_ids,
}

struct BatchGetUserInfoResponse {
    1: required BaseResp base,
    2: optional list<UserInfo> users,
}

// ============================================================
// Service
// ============================================================
service UserService {
    RegisterResponse Register(1: RegisterRequest req),
    LoginResponse Login(1: LoginRequest req),
    GetUserResponse GetUser(1: GetUserRequest req),
    UpdateUserResponse UpdateUser(1: UpdateUserRequest req),
    RefreshTokenResponse RefreshToken(1: RefreshTokenRequest req),
    BatchGetUserInfoResponse BatchGetUserInfo(1: BatchGetUserInfoRequest req),
}
