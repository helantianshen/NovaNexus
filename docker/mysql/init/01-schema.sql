-- NovaNexus Database Schema
-- Initialization script for MySQL 8.0

CREATE DATABASE IF NOT EXISTS novanexus CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE novanexus;

-- ============================================================
-- User Service
-- ============================================================
CREATE TABLE IF NOT EXISTS users (
    id          BIGINT       NOT NULL AUTO_INCREMENT PRIMARY KEY,
    username    VARCHAR(64)  NOT NULL COMMENT '用户名，唯一',
    password    VARCHAR(256) NOT NULL COMMENT 'bcrypt 加密密码',
    nickname    VARCHAR(128) NOT NULL DEFAULT '' COMMENT '昵称',
    avatar      VARCHAR(512) NOT NULL DEFAULT '' COMMENT '头像URL',
    email       VARCHAR(128) NOT NULL DEFAULT '' COMMENT '邮箱',
    phone       VARCHAR(32)  NOT NULL DEFAULT '' COMMENT '手机号',
    gender      TINYINT      NOT NULL DEFAULT 0 COMMENT '0:unknown 1:male 2:female',
    status      TINYINT      NOT NULL DEFAULT 1 COMMENT '1:正常 2:禁用',
    created_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_username (username),
    KEY idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- ============================================================
-- Refresh Token
-- ============================================================
CREATE TABLE IF NOT EXISTS refresh_tokens (
    id          BIGINT       NOT NULL AUTO_INCREMENT PRIMARY KEY,
    user_id     BIGINT       NOT NULL COMMENT '用户ID',
    token       VARCHAR(256) NOT NULL COMMENT 'Refresh Token',
    expires_at  DATETIME     NOT NULL COMMENT '过期时间',
    created_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    KEY idx_user_id (user_id),
    KEY idx_token (token)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='刷新令牌表';

-- ============================================================
-- Message Service
-- ============================================================
CREATE TABLE IF NOT EXISTS messages (
    id           BIGINT    NOT NULL AUTO_INCREMENT PRIMARY KEY,
    from_id      BIGINT    NOT NULL COMMENT '发送者ID',
    to_id        BIGINT    NOT NULL COMMENT '接收者ID(用户或群)',
    chat_type    TINYINT   NOT NULL DEFAULT 1 COMMENT '1=单聊 2=群聊',
    content_type TINYINT   NOT NULL DEFAULT 1 COMMENT '1=text 2=image 3=file 4=voice',
    content      TEXT      NOT NULL COMMENT '消息内容',
    status       TINYINT   NOT NULL DEFAULT 1 COMMENT '1=sent 2=delivered 3=read',
    created_at   DATETIME  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    KEY idx_from_id (from_id),
    KEY idx_to_chat_time (to_id, chat_type, created_at),
    KEY idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='消息表';

-- ============================================================
-- Friend Service
-- ============================================================
CREATE TABLE IF NOT EXISTS friend_requests (
    id          BIGINT    NOT NULL AUTO_INCREMENT PRIMARY KEY,
    from_id     BIGINT    NOT NULL COMMENT '申请人ID',
    to_id       BIGINT    NOT NULL COMMENT '被申请人ID',
    message     VARCHAR(256) NOT NULL DEFAULT '' COMMENT '申请附言',
    status      TINYINT   NOT NULL DEFAULT 1 COMMENT '1=pending 2=accepted 3=rejected',
    created_at  DATETIME  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME  NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    KEY idx_from_id (from_id),
    KEY idx_to_status (to_id, status),
    UNIQUE KEY uk_from_to (from_id, to_id)   -- 防止重复申请
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='好友申请表';

CREATE TABLE IF NOT EXISTS friendships (
    id          BIGINT    NOT NULL AUTO_INCREMENT PRIMARY KEY,
    user_id     BIGINT    NOT NULL COMMENT '用户ID',
    friend_id   BIGINT    NOT NULL COMMENT '好友ID',
    remark      VARCHAR(128) NOT NULL DEFAULT '' COMMENT '备注名',
    created_at  DATETIME  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_user_friend (user_id, friend_id),
    KEY idx_user_id (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='好友关系表';

CREATE TABLE IF NOT EXISTS blocks (
    id          BIGINT    NOT NULL AUTO_INCREMENT PRIMARY KEY,
    user_id     BIGINT    NOT NULL COMMENT '拉黑方',
    blocked_id  BIGINT    NOT NULL COMMENT '被拉黑方',
    created_at  DATETIME  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_user_blocked (user_id, blocked_id),
    KEY idx_user_id (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='黑名单表';

-- ============================================================
-- Group Service
-- ============================================================
CREATE TABLE IF NOT EXISTS groups_t (
    id           BIGINT       NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name         VARCHAR(128) NOT NULL,
    avatar       VARCHAR(512) NOT NULL DEFAULT '',
    owner_id     BIGINT       NOT NULL,
    announcement VARCHAR(1024) NOT NULL DEFAULT '',
    type         TINYINT      NOT NULL DEFAULT 2 COMMENT '1=public 2=private',
    created_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    KEY idx_owner (owner_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='群组表';

CREATE TABLE IF NOT EXISTS group_members (
    id        BIGINT   NOT NULL AUTO_INCREMENT PRIMARY KEY,
    group_id  BIGINT   NOT NULL,
    user_id   BIGINT   NOT NULL,
    role      TINYINT  NOT NULL DEFAULT 3 COMMENT '1=owner 2=admin 3=member',
    joined_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_group_user (group_id, user_id),
    KEY idx_user_id (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='群成员表';
